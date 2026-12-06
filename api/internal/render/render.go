// Package render is the HTTP transport-level helper layer. It centralizes JSON
// encoding and the single mapping table from domain sentinel errors to HTTP
// statuses (clean_architecture.md §7.5). Handlers call render.JSON and
// render.Error — they never write status codes by hand.
package render

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ceffo/critical/api/internal/domain"
	"github.com/ceffo/critical/api/internal/domain/psionics"
	"github.com/ceffo/critical/api/internal/domain/saves"
	"github.com/ceffo/critical/api/internal/domain/service/actionlogsvc"
	"github.com/ceffo/critical/api/internal/domain/service/authsvc"
	"github.com/ceffo/critical/api/internal/domain/service/buffsvc"
	"github.com/ceffo/critical/api/internal/domain/service/castsvc"
	"github.com/ceffo/critical/api/internal/domain/service/charactersvc"
	"github.com/ceffo/critical/api/internal/domain/service/classentrysvc"
	"github.com/ceffo/critical/api/internal/domain/service/combatsvc"
	"github.com/ceffo/critical/api/internal/domain/service/dicesvc"
	"github.com/ceffo/critical/api/internal/domain/service/dualclasssvc"
	"github.com/ceffo/critical/api/internal/domain/service/itemsvc"
	"github.com/ceffo/critical/api/internal/domain/service/learnsvc"
	"github.com/ceffo/critical/api/internal/domain/service/levelupsvc"
	"github.com/ceffo/critical/api/internal/domain/service/prepsvc"
	"github.com/ceffo/critical/api/internal/domain/service/psionicsvc"
	"github.com/ceffo/critical/api/internal/domain/service/ruletablesvc"
	"github.com/ceffo/critical/api/internal/domain/service/spelleffectsvc"
	"github.com/ceffo/critical/api/internal/domain/service/spellsvc"
	"github.com/ceffo/critical/api/internal/domain/service/turnsvc"
	"github.com/ceffo/critical/api/internal/domain/spellbook"
)

// JSON writes v as JSON with the given status code. Encoding errors are logged,
// not surfaced — the response headers have already been flushed.
func JSON(ctx context.Context, w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		Logger(ctx).Warn("response encode", "error", err)
	}
}

// OK writes 200 with v.
func OK(ctx context.Context, w http.ResponseWriter, v any) { JSON(ctx, w, http.StatusOK, v) }

// HandlerFunc is the handler shape used by every REST handler: parse the
// request, call a service, render the result, and return any failure instead
// of rendering it. Handle adapts it to http.HandlerFunc and renders the error
// through the central mapping table.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Handle adapts h to a net/http handler. A non-nil error from h is rendered
// with Error.
func Handle(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			Error(r.Context(), w, err)
		}
	}
}

// Error renders an error response, mapping known domain sentinels to specific
// HTTP statuses. Anything unknown becomes a 500.
func Error(ctx context.Context, w http.ResponseWriter, err error) {
	status, body := ErrorBody(err)
	if status >= 500 {
		Logger(ctx).Error("internal error", "error", err)
	} else {
		Logger(ctx).Info("client error", "status", status, "error", err)
	}
	JSON(ctx, w, status, body)
}

// ErrorBody is the status and the body (error, code and the fields of a
// field, budget or known-powers refusal) Error renders for err; a response
// that embeds a refusal in a 200 uses it so the web words it through the
// same apiError key.
func ErrorBody(err error) (int, map[string]any) {
	status, code, msg := mapError(err)
	body := map[string]any{"error": msg, "code": code}
	// A field error's message stays verbatim for the web: invalid_input is
	// deliberately not localized, the message says what is wrong with the field.
	var fe *domain.FieldError
	if errors.As(err, &fe) {
		body["error"], body["field"] = fe.Message, fe.Field
	}
	// A budget refusal (ADR 0037 step 10) names the pool's field and its
	// figures; the web words them.
	var be *domain.BudgetError
	if errors.As(err, &be) {
		body["field"], body["spent"], body["limit"] = be.Field, be.Spent, be.Limit
	}
	// A known-powers refusal (ADR 0043 step 9) carries its own code and the
	// figures the web words: the power or discipline, the slot kind and the
	// count against the limit.
	var rf *psionics.Refusal
	if errors.As(err, &rf) {
		body["power"], body["discipline"] = rf.Power, rf.Discipline
		body["slot"], body["count"], body["limit"] = rf.Slot, rf.Count, rf.Limit
	}
	return status, body
}

// CodeUnavailable is the error code of a request the database could not serve
// in time (503).
const CodeUnavailable = "database_unavailable"

// CodeBadRequest is the error code of a request that could not be parsed.
const CodeBadRequest = "bad_request"

// CodeOverBudget is the code of a refusal over a budget (ADR 0037 step 10): a save that grows an
// overspend, and a creation draft's refusal of one.
const CodeOverBudget = "over_budget"

// StatusError is an error that carries its own HTTP status and client-facing
// message. Handlers return it for request-parsing failures (bad JSON, bad path
// params), where there is no domain sentinel to map.
type StatusError struct {
	Status  int
	Message string
}

func (e *StatusError) Error() string { return e.Message }

// BadRequestError returns a StatusError rendered as 400 with msg.
func BadRequestError(msg string) error {
	return &StatusError{Status: http.StatusBadRequest, Message: msg}
}

// mapping is one row of the sentinel -> HTTP status + error code table. A
// specific sentinel goes above the generic one it wraps (the first match wins). message returns the
// client-facing text; nil means err.Error().
type mapping struct {
	target  error
	status  int
	code    string // stable, machine-readable; the web words it (en + fr)
	message func(err error) string
}

func fixed(msg string) func(error) string { return func(error) string { return msg } }

// mappings is the single registry of sentinel errors and their HTTP
// responses, checked in order with errors.Is. Adding a new sentinel means
// adding a row here; handlers stay untouched (clean_architecture.md §7.5).
//
// Service-local sentinels (combatsvc, spellsvc, actionlogsvc) are registered directly: render
// is transport-layer code and may depend inward on the service packages, while
// services never import render, so layering holds without widening domain.
var mappings = []mapping{
	// A request the database could not serve within its deadline: stopped,
	// starting or starved (the connection gate of storage/postgres, the
	// request deadline of middleware.Deadline). Only this error: a deadline
	// passed elsewhere (an identity provider too slow) is not the database. The web retries reads and
	// shows the state; it never resends a write by itself.
	{target: domain.ErrUnavailable, status: http.StatusServiceUnavailable, code: CodeUnavailable, message: fixed("database unavailable")},
	// The login and session refusals of ADR 0029 (steps 3.7, 4, 5.2): the
	// login callback redirects to the login page with the code instead.
	{target: authsvc.ErrSessionExpired, status: http.StatusUnauthorized, code: "session_expired"},
	{target: authsvc.ErrUnauthenticated, status: http.StatusUnauthorized, code: "unauthenticated"},
	{target: authsvc.ErrCrossOrigin, status: http.StatusForbidden, code: "cross_origin"},
	{target: authsvc.ErrStateMismatch, status: http.StatusBadRequest, code: "login_state_mismatch"},
	{target: authsvc.ErrLoginFailed, status: http.StatusUnauthorized, code: "login_failed", message: fixed("login failed")},
	{target: authsvc.ErrEmailUnverified, status: http.StatusForbidden, code: "email_unverified"},
	{target: authsvc.ErrNotInvited, status: http.StatusForbidden, code: "not_invited"},
	{target: authsvc.ErrUserDisabled, status: http.StatusForbidden, code: "user_disabled"},
	{target: authsvc.ErrRootProtected, status: http.StatusConflict, code: "root_admin_protected"},
	{target: authsvc.ErrRootTaken, status: http.StatusConflict, code: "root_admin_taken"},
	{target: authsvc.ErrAdminOnly, status: http.StatusForbidden, code: "admin_only"},
	{target: authsvc.ErrEmailHasUser, status: http.StatusConflict, code: "email_has_user"},
	{target: authsvc.ErrAlreadyInvited, status: http.StatusConflict, code: "already_invited"},
	{target: authsvc.ErrInviteNotFound, status: http.StatusNotFound, code: "invite_not_found"},
	{target: authsvc.ErrInviteNotPending, status: http.StatusConflict, code: "invite_not_pending"},
	{target: authsvc.ErrUserNotFound, status: http.StatusNotFound, code: "user_not_found"},
	// A user with no current character (ADR 0029 step 7.2): the web offers
	// to create the first one.
	{target: charactersvc.ErrNoCurrentCharacter, status: http.StatusNotFound, code: "no_character"},
	// A request for a character that is not the current one any more: the
	// web reloads (step 7.2).
	{target: charactersvc.ErrCharacterChanged, status: http.StatusConflict, code: "character_changed"},
	// A request that changes something while it names a viewed character
	// (ADR 0029 step 11.3): refused before any service runs.
	{target: charactersvc.ErrReadOnly, status: http.StatusForbidden, code: "read_only"},
	{target: buffsvc.ErrNoInitiative, status: http.StatusConflict, code: "no_initiative"},
	{target: buffsvc.ErrInitiativeNotOnTop, status: http.StatusConflict, code: "initiative_not_on_top"},
	// Learning a spell (ADR 0030 step 20.1 and 20.2): refused before any
	// die; the web words each with the derived spellbook's limits.
	{target: learnsvc.ErrNoSpellbook, status: http.StatusBadRequest, code: "no_spellbook"},
	{target: learnsvc.ErrNotAWizardSpell, status: http.StatusBadRequest, code: "not_a_wizard_spell"},
	{target: learnsvc.ErrAlreadyKnown, status: http.StatusConflict, code: "already_in_spellbook"},
	{target: learnsvc.ErrAboveIntelligence, status: http.StatusBadRequest, code: "spell_level_above_intelligence"},
	{target: learnsvc.ErrAboveClass, status: http.StatusBadRequest, code: "spell_level_above_class"},
	{target: learnsvc.ErrLevelFull, status: http.StatusBadRequest, code: "spellbook_level_full"},
	{target: learnsvc.ErrFailedAtLevel, status: http.StatusBadRequest, code: "spell_learn_failed_at_level"},
	{target: learnsvc.ErrNoFreeSpellOwed, status: http.StatusBadRequest, code: "no_free_spell_owed"},
	{target: learnsvc.ErrFreeSpellWrongLevel, status: http.StatusBadRequest, code: "free_spell_wrong_level"},
	// A specialist wizard's spellbook (ADR 0050 steps 6 and 8).
	// Learn, Ajouter, the free spell, a preparation and a blank extra slot's
	// pick (steps 6 and 11): one sentinel for every service.
	{target: spellbook.ErrSchoolOpposed, status: http.StatusBadRequest, code: "spell_school_opposed"},
	{target: learnsvc.ErrFreeSpellNotOfSchool, status: http.StatusBadRequest, code: "free_spell_not_of_school"},
	// A specialist's school slot holds only a spell of his school (step 10);
	// before ErrInvalidInput's row, which it wraps.
	{target: prepsvc.ErrSchoolSlot, status: http.StatusBadRequest, code: "school_slot_needs_school_spell"},
	// A save's specialist caster flag names a wizard spell (step 13); before
	// ErrInvalidInput's row, which it wraps.
	{target: saves.ErrCasterSpecialistNeedsSpell, status: http.StatusBadRequest, code: "caster_specialist_needs_spell"},
	{target: ruletablesvc.ErrCannotTurn, status: http.StatusBadRequest, code: "cannot_turn_undead"},
	{target: turnsvc.ErrClassCannotTurn, status: http.StatusBadRequest, code: "class_cannot_turn"},
	{target: levelupsvc.ErrNotPending, status: http.StatusConflict, code: "level_up_not_pending"},
	// Taking a new class (ADR 0042 steps 2.2 and 3): refused before anything is written.
	{target: dualclasssvc.ErrNotAllowed, status: http.StatusConflict, code: "dualclass_not_allowed"},
	{target: dualclasssvc.ErrPrimeRequisiteTooLow, status: http.StatusConflict, code: "prime_requisite_too_low"},
	{target: dualclasssvc.ErrLevelTooLow, status: http.StatusConflict, code: "level_too_low"},
	{target: dualclasssvc.ErrClassAlreadyLeft, status: http.StatusConflict, code: "class_already_left"},
	{target: dualclasssvc.ErrSameClass, status: http.StatusConflict, code: "dualclass_same_class"},
	{target: dualclasssvc.ErrMinimumsNotMet, status: http.StatusConflict, code: "dualclass_minimums_not_met"},
	{target: dualclasssvc.ErrAlignmentNotAllowed, status: http.StatusConflict, code: "dualclass_alignment_not_allowed"},
	// Switching an entry to another class of its group (ADR 0050 step 15.1).
	{target: classentrysvc.ErrNotAllowed, status: http.StatusConflict, code: "class_switch_not_allowed"},
	{target: classentrysvc.ErrMinimumsNotMet, status: http.StatusConflict, code: "class_switch_minimums_not_met"},
	{target: classentrysvc.ErrAlignmentNotAllowed, status: http.StatusConflict, code: "class_switch_alignment_not_allowed"},
	{target: classentrysvc.ErrMultiClassNotAllowed, status: http.StatusConflict, code: "multiclass_class_not_allowed"},
	{target: dicesvc.ErrTooManyFavourites, status: http.StatusConflict, code: "too_many_favourites"},
	{target: spelleffectsvc.ErrUnknownMode, status: http.StatusBadRequest, code: "unknown_spell_mode"},
	{target: castsvc.ErrReceivedRolls, status: http.StatusBadRequest, code: "invalid_received_rolls"},
	{target: spelleffectsvc.ErrNoExposure, status: http.StatusBadRequest, code: "no_exposure"},
	{target: spelleffectsvc.ErrNotAnEffect, status: http.StatusBadRequest, code: "spell_not_an_effect"},
	{target: spelleffectsvc.ErrEndCauseRequired, status: http.StatusBadRequest, code: "end_cause_required"},
	// ADR 0037 step 10: a save that grows an overspend; nothing written.
	{target: domain.ErrOverBudget, status: http.StatusConflict, code: CodeOverBudget},
	{target: domain.ErrInvalidInput, status: http.StatusBadRequest, code: "invalid_input"},
	{target: domain.ErrConflict, status: http.StatusConflict, code: "conflict"},
	{target: domain.ErrCharacterNotFound, status: http.StatusNotFound, code: "character_not_found"},
	// Also the row of authsvc.ErrDevLoginDisabled and ErrGoogleLoginDisabled, which wrap it: a login
	// route that does not exist on this server answers 404, not 500.
	{target: domain.ErrNotFound, status: http.StatusNotFound, code: "not_found"},
	// ADR 0006 step 10.2: a save the character was immune to has no roll to adjust.
	{target: combatsvc.ErrSaveImmune, status: http.StatusConflict, code: "save_immune"},
	{target: combatsvc.ErrWeaponNotFound, status: http.StatusNotFound, code: "weapon_not_found", message: fixed("weapon not found")},
	{target: itemsvc.ErrItemNotFound, status: http.StatusNotFound, code: "item_not_found"},
	{target: itemsvc.ErrItemEmpty, status: http.StatusConflict, code: "item_empty"},
	{target: itemsvc.ErrNotUsable, status: http.StatusConflict, code: "item_not_usable"},
	{target: itemsvc.ErrNotRestockable, status: http.StatusConflict, code: "item_not_restockable"},
	// ADR 0049 steps 5 and 7: an ability the item does not have, and one whose limit cannot pay a use.
	{target: itemsvc.ErrAbilityNotFound, status: http.StatusNotFound, code: "ability_not_found"},
	{target: itemsvc.ErrAbilityExhausted, status: http.StatusConflict, code: "exhausted"},
	{target: spellsvc.ErrSpellNotFound, status: http.StatusNotFound, code: "spell_not_found"},
	{target: spellsvc.ErrSlotAlreadyUsed, status: http.StatusConflict, code: "slot_already_used"},
	{target: spellsvc.ErrInvalidSlotIndex, status: http.StatusBadRequest, code: "invalid_slot_index"},
	{target: prepsvc.ErrNotInSpellbook, status: http.StatusBadRequest, code: "not_in_spellbook"},
	{target: prepsvc.ErrOverLimit, status: http.StatusConflict, code: "prep_over_limit"},
	{target: actionlogsvc.ErrAlreadyVoided, status: http.StatusConflict, code: "entry_already_voided"},
	{target: actionlogsvc.ErrNotAmendable, status: http.StatusBadRequest, code: "entry_not_amendable"},
	{target: actionlogsvc.ErrNotLatest, status: http.StatusConflict, code: "entry_not_latest"},
	{target: actionlogsvc.ErrTopChanged, status: http.StatusConflict, code: "log_top_changed"},
	{target: actionlogsvc.ErrNothingToUndo, status: http.StatusConflict, code: "nothing_to_undo"},
	{target: actionlogsvc.ErrRedoChanged, status: http.StatusConflict, code: "log_redo_changed"},
	{target: actionlogsvc.ErrNothingToRedo, status: http.StatusConflict, code: "nothing_to_redo"},
	{target: actionlogsvc.ErrSnapshotNotReencoded, status: http.StatusConflict, code: "snapshot_not_reencoded"},
	// ADR 0043 step 9: a list of known powers over the rules (its code is the
	// refusal's own, set in mapError) and a save for a character with no psionics.
	{target: psionics.ErrRefused, status: http.StatusConflict, code: "psionic_refused"},
	{target: psionicsvc.ErrNotPsionicist, status: http.StatusConflict, code: "not_a_psionicist"},
	// ADR 0043 steps 10 and 11: a power's use refused before the roll.
	{target: psionicsvc.ErrPowerNotKnown, status: http.StatusConflict, code: "power_not_known"},
	{target: psionicsvc.ErrNeedsContact, status: http.StatusConflict, code: "needs_contact"},
	{target: psionicsvc.ErrNotEnoughPSP, status: http.StatusConflict, code: "not_enough_psp"},
	{target: psionicsvc.ErrPowerNotMaintained, status: http.StatusConflict, code: "power_not_maintained"},
	// ADR 0044 steps 4 and 8: a defence mode's raise and use refused.
	{target: psionicsvc.ErrNotInCombat, status: http.StatusConflict, code: "not_in_combat"},
	{target: psionicsvc.ErrNotADefenceMode, status: http.StatusConflict, code: "not_a_defence_mode"},
	{target: psionicsvc.ErrDefenceModeIsRaised, status: http.StatusConflict, code: "defence_mode_is_raised"},
	// ADR 0044 step 7: an attack of a power that is not an attack mode.
	{target: psionicsvc.ErrNotAnAttackMode, status: http.StatusConflict, code: "not_an_attack_mode"},
	// ADR 0044 steps 9 and 10: the contact power's refusals, and a power
	// whose cost is contact with no contact held from an earlier round.
	{target: psionicsvc.ErrNotAContactPower, status: http.StatusConflict, code: "not_a_contact_power"},
	{target: psionicsvc.ErrMindClosed, status: http.StatusConflict, code: "mind_closed"},
	{target: psionicsvc.ErrNoContact, status: http.StatusConflict, code: "no_contact"},
	{target: psionicsvc.ErrUseContactRoute, status: http.StatusConflict, code: "use_contact_route"},
	{target: psionicsvc.ErrLevelOutOfTable, status: http.StatusBadRequest, code: "level_out_of_table"},
	{target: psionicsvc.ErrRecoveryWhileMaintaining, status: http.StatusConflict, code: "psp_recovery_while_maintaining"},
	// ADR 0043 step 5: a PSP change for a character with no PSP maximum.
	{target: actionlogsvc.ErrNoPSPPool, status: http.StatusBadRequest, code: "no_psp_pool"},
}

// Code is the stable error code of err, as Error would render it (the login
// callback puts it in its redirect to the login page, ADR 0029 step 3.7).
func Code(err error) string {
	_, code, _ := mapError(err)
	return code
}

func mapError(err error) (int, string, string) {
	var se *StatusError
	if errors.As(err, &se) {
		return se.Status, CodeBadRequest, se.Message
	}
	for _, m := range mappings {
		if errors.Is(err, m.target) {
			code := m.code
			// A known-powers refusal is coded by the rule it broke.
			var rf *psionics.Refusal
			if errors.As(err, &rf) {
				code = rf.Code
			}
			if m.message != nil {
				return m.status, code, m.message(err)
			}
			return m.status, code, err.Error()
		}
	}
	return http.StatusInternalServerError, "internal", err.Error()
}

// Logger extracts a *slog.Logger from ctx, or returns the default.
func Logger(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return slog.Default()
	}
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// WithLogger returns a copy of ctx that carries log under the package-private
// key used by Logger. Middleware uses this to attach a request-scoped logger.
func WithLogger(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, log)
}

type loggerKey struct{}

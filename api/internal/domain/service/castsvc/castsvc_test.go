package castsvc_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ceffo/critical/api/internal/adapters/spelleffectsadpt"
	"github.com/ceffo/critical/api/internal/domain"
	"github.com/ceffo/critical/api/internal/domain/actionlog"
	"github.com/ceffo/critical/api/internal/domain/localized"
	"github.com/ceffo/critical/api/internal/domain/service/buffsvc"
	"github.com/ceffo/critical/api/internal/domain/service/castsvc"
	"github.com/ceffo/critical/api/internal/domain/service/castsvc/mocks"
	"github.com/ceffo/critical/api/internal/domain/service/charactersvc"
	"github.com/ceffo/critical/api/internal/domain/service/charactersvc/viewtest"
	"github.com/ceffo/critical/api/internal/domain/service/itemsvc"
	"github.com/ceffo/critical/api/internal/domain/service/prepsvc"
	"github.com/ceffo/critical/api/internal/domain/service/spelleffectsvc"
	"github.com/ceffo/critical/api/internal/domain/service/spellsvc"
	"github.com/ceffo/critical/api/internal/domain/spellstats"
	"github.com/ceffo/critical/api/pkg/formula"
)

const (
	charID     = int64(1)
	bardLevel  = 15
	buffsAdded = "added-buff"
)

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }
func boolPtr(v bool) *bool        { return &v }

// catalog is the real seed: the tests check the spells behave per their
// seed entries.
func catalog(t *testing.T) spelleffectsvc.Catalog {
	t.Helper()
	c, err := spelleffectsadpt.New(filepath.Join("..", "..", "..", "..", "testdata", "seeds"), testGroups)
	require.NoError(t, err)
	return c
}

// seqDice returns the queued values in order and fails the test when a roll
// is not accounted for.
type seqDice struct {
	t     *testing.T
	vals  []int
	sides []int
}

func (d *seqDice) RollDie(sides int) int {
	d.t.Helper()
	if len(d.vals) == 0 {
		d.t.Fatalf("unexpected d%d roll", sides)
	}
	v := d.vals[0]
	d.vals = d.vals[1:]
	d.sides = append(d.sides, sides)
	return v
}

type fakeTx struct{ calls int }

func (f *fakeTx) InTx(ctx context.Context, fn func(context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fixture struct {
	svc   castsvc.SVC
	slots *mocks.MockSlots
	texts *mocks.MockTexts
	buffs *mocks.MockBuffs
	items *mocks.MockItems
	// worn are the pieces a mage caster's cast reads (ADR 0042 step 16.2).
	worn    []itemsvc.Item
	attacks *mocks.MockAttacks
	// initiative records the causes the casts corrected the initiative by
	// (ADR 0035 item 6.2).
	initiative  *mocks.MockInitiative
	corrections []buffsvc.InitiativeModifier
	// correctedAfter is how many entries were recorded when each correction
	// came (it must be the transaction's last entry).
	correctedAfter []int
	// stats are the parsed stat blocks Describe serves, by spell id (none:
	// a spell without, its casting time special).
	stats map[string]spellstats.Stats
	// schools are the school codes Describe serves for a wizard spell, by
	// spell id (none: a spell with no class or school; ADR 0050 step 11).
	schools map[string][]string
	dice    *seqDice
	tx      *fakeTx
	entries []actionlog.NewEntry
	added   []buffsvc.BuffEffect
	saved   [][]spellsvc.SpellSlot
}

func newFixture(t *testing.T, dice ...int) *fixture {
	t.Helper()
	return newFixtureWith(t, catalog(t), dice...)
}

// newFixtureWith is newFixture over another spell-effects catalog.
func newFixtureWith(t *testing.T, effects spelleffectsvc.Catalog, dice ...int) *fixture {
	t.Helper()
	return newFixtureOf(t, effects, casterOf("bard"), dice...)
}

// newFixtureOf is newFixtureWith for another caster.
func newFixtureOf(t *testing.T, effects spelleffectsvc.Catalog, caster charactersvc.View, dice ...int) *fixture {
	t.Helper()
	f := &fixture{
		slots:      mocks.NewMockSlots(t),
		texts:      mocks.NewMockTexts(t),
		buffs:      mocks.NewMockBuffs(t),
		items:      mocks.NewMockItems(t),
		attacks:    mocks.NewMockAttacks(t),
		initiative: mocks.NewMockInitiative(t),
		dice:       &seqDice{t: t, vals: dice},
		tx:         &fakeTx{},
	}
	chars := mocks.NewMockCharacters(t)
	chars.EXPECT().View(mock.Anything, charID).Return(caster, nil).Maybe()
	if wearsNothing(caster) {
		// ADR 0042 step 16.2: a mage's cast reads the worn armour, the
		// fixture's worn pieces (none unless a test sets them).
		f.items.EXPECT().List(mock.Anything, charID).RunAndReturn(func(context.Context, int64) ([]itemsvc.Item, error) {
			return f.worn, nil
		}).Maybe()
	}
	log := mocks.NewMockLog(t)
	log.EXPECT().Record(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, e actionlog.NewEntry) (int64, error) {
			f.entries = append(f.entries, e)
			return int64(len(f.entries)), nil
		}).Maybe()
	// The ledger total: the sum of the deltas recorded (no floor here; the
	// composition tests use the real one).
	log.EXPECT().HPTotal(mock.Anything, charID).RunAndReturn(
		func(context.Context, int64) (int, error) {
			total := 0
			for _, e := range f.entries {
				total += e.HPDelta
			}
			return total, nil
		}).Maybe()
	f.texts.EXPECT().Describe(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, id string) (spellsvc.Spell, bool, error) {
			if id == "no_such_spell" {
				return spellsvc.Spell{}, false, nil
			}
			sp := spellsvc.Spell{Name: localized.Of("Text of " + id), Description: localized.Of("desc " + id), Stats: f.stats[id]}
			if schools, ok := f.schools[id]; ok {
				sp.Class, sp.Schools = "Wizard", schools
			}
			return sp, true, nil
		}).Maybe()
	f.buffs.EXPECT().Add(mock.Anything, charID, mock.Anything).RunAndReturn(
		func(_ context.Context, _ int64, b buffsvc.BuffEffect) (buffsvc.BuffEffect, actionlog.Snapshot, error) {
			b.ID = buffsAdded
			f.added = append(f.added, b)
			return b, actionlog.Snapshot{Key: buffsvc.StateKeyBuffs, Before: json.RawMessage(`[]`), After: json.RawMessage(`[1]`)}, nil
		}).Maybe()
	f.initiative.EXPECT().CorrectInitiative(mock.Anything, charID, mock.Anything).RunAndReturn(
		func(_ context.Context, _ int64, cause buffsvc.InitiativeModifier) (*buffsvc.Initiative, error) {
			f.corrections = append(f.corrections, cause)
			f.correctedAfter = append(f.correctedAfter, len(f.entries))
			return nil, nil
		}).Maybe()
	f.slots.EXPECT().SaveSlots(mock.Anything, charID, mock.Anything).RunAndReturn(
		func(_ context.Context, _ int64, s []spellsvc.SpellSlot) error {
			f.saved = append(f.saved, s)
			return nil
		}).Maybe()
	svc, err := castsvc.New(castsvc.Deps{
		Slots: f.slots, Effects: effects, Texts: f.texts, Buffs: f.buffs, Initiative: f.initiative,
		Items: f.items, Attacks: f.attacks,
		Characters: chars, Dice: f.dice, Log: log, Tx: f.tx,
	})
	require.NoError(t, err)
	f.svc = svc
	return f
}

func (f *fixture) prepared(slots ...spellsvc.SpellSlot) {
	f.slots.EXPECT().GetSlots(mock.Anything, charID).Return(slots, nil).Once()
}

func slot(id, name string, level int) spellsvc.SpellSlot {
	return spellsvc.SpellSlot{Level: level, SpellID: id, PreparedSpellName: name}
}

func keys(snaps []actionlog.Snapshot) []string {
	out := []string{}
	for _, s := range snaps {
		out = append(out, s.Key)
	}
	return out
}

// The Bard casts at level 15. Each spell per its seed entry, with injected dice.
func TestCast_PerSeedEntry(t *testing.T) {
	tests := []struct {
		name     string
		slot     spellsvc.SpellSlot
		onSelf   *bool
		dice     []int
		wantBuff *buffsvc.BuffEffect // nil: no buff on the Bard
		// wantRow is the row with no effects a spell that lasts rounds puts
		// on the list (ADR 0004 step 20; nil: none).
		wantRow  *buffsvc.BuffEffect
		wantDmg  *castsvc.DamageResult
		textOnly castsvc.TextOnly
		check    func(t *testing.T, r castsvc.CastResult)
	}{
		{
			name: "stoneskin: 1d4 + level/2 layers, until discharged",
			slot: slot("stoneskin", "Stoneskin", 4), dice: []int{3},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Stoneskin", SpellID: "stoneskin", Charges: 3 + 7},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Nil(t, r.Buff.Duration)
				assert.Equal(t, "attacks", r.Buff.ChargeUnit)
				assert.Equal(t, []castsvc.DieRoll{{Sides: 4, Value: 3}}, r.Buff.Charges.Dice)
			},
		},
		{
			name: "mirror image: 3 rd/level and 1d4 + level/3 images",
			slot: slot("mirror_image", "Mirror Image", 2), dice: []int{2},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Mirror Image", SpellID: "mirror_image", Duration: 45, Charges: 2 + 5},
		},
		{
			name: "mirror image caps at 8 images",
			slot: slot("mirror_image", "Mirror Image", 2), dice: []int{4},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Mirror Image", SpellID: "mirror_image", Duration: 45, Charges: 8},
		},
		{
			// ADR 0033 step 11: haste's -2 is the buff's initiative effect.
			name:     "haste: 3 + level rounds, initiative -2; extra attacks and movement are shown, not tracked",
			slot:     slot("haste", "Haste", 3),
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Haste", SpellID: "haste", Duration: 18, Effects: buffsvc.BuffEffects{Initiative: intPtr(-2)}},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Equal(t, []castsvc.Untracked{
					{Key: "attacks_pct", Value: 200}, {Key: "move_pct", Value: 200},
				}, r.Untracked)
			},
		},
		{
			// ADR 0004 step 20.5: its row is marked as not on him, no effects.
			name: "slow (hostile area spell) does not land on the Bard by default",
			slot: slot("slow", "Slow", 3), textOnly: castsvc.TextOnlyNotOnSelf,
			wantRow: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Slow", SpellID: "slow", Duration: 18, OnOther: true},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Equal(t, buffsvc.BuffEffects{ToHit: intPtr(-4), AC: intPtr(4)}, r.Buff.Buff.Effects, "the rolls stay shown for the ones it hit")
			},
		},
		{
			name: "slow cast on the Bard (its alternate target) lands on him",
			slot: slot("slow", "Slow", 3), onSelf: boolPtr(true),
			wantBuff: &buffsvc.BuffEffect{
				ID: buffsAdded, Name: "Slow", SpellID: "slow", Duration: 18,
				Effects: buffsvc.BuffEffects{ToHit: intPtr(-4), AC: intPtr(4)},
			},
		},
		{
			name: "stoneskin cast on an ally: rolled but not on the Bard",
			slot: slot("stoneskin", "Stoneskin", 4), onSelf: boolPtr(false), dice: []int{1},
			textOnly: castsvc.TextOnlyNotOnSelf,
			check: func(t *testing.T, r castsvc.CastResult) {
				require.NotNil(t, r.Buff)
				assert.False(t, r.Buff.Applied)
				assert.Equal(t, 8, r.Buff.Buff.Charges)
			},
		},
		{
			name: "mirror image is self-only: on-self false is ignored",
			slot: slot("mirror_image", "Mirror Image", 2), onSelf: boolPtr(false), dice: []int{1},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Mirror Image", SpellID: "mirror_image", Duration: 45, Charges: 6},
		},
		{
			name: "enlarge: damage multiplier 100% + 10%/level",
			slot: slot("enlarge", "Enlarge", 1),
			wantBuff: &buffsvc.BuffEffect{
				ID: buffsAdded, Name: "Enlarge", SpellID: "enlarge", Duration: 75,
				Effects: buffsvc.BuffEffects{SpellsBuff: floatPtr(2.5)},
			},
		},
		{
			name: "fireball: 1d6 per level, max 10d6; save for half noted",
			slot: slot("fireball", "Fireball", 3), dice: []int{1, 2, 3, 4, 5, 6, 1, 2, 3, 4},
			wantDmg: &castsvc.DamageResult{Dice: "(min(level,10))d6", Type: "fire", Instances: 1, Rounds: 1, Total: 31},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Equal(t, &spelleffectsvc.Save{Type: "spell", Effect: spelleffectsvc.SaveHalf}, r.Save)
				require.Len(t, r.Damage.Rolls, 1)
				assert.Len(t, r.Damage.Rolls[0].Dice, 10)
			},
		},
		{
			name: "magic missile: 5 missiles of 1d4+1 at level 9+",
			slot: slot("magic_missile", "Magic Missile", 1), dice: []int{1, 2, 3, 4, 1},
			wantDmg: &castsvc.DamageResult{Dice: "1d4+1", Type: "force", Instances: 5, Rounds: 1, Total: 2 + 3 + 4 + 5 + 2},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Nil(t, r.Save, "no saving throw")
				require.Len(t, r.Damage.Rolls, 5)
				assert.Equal(t, 5, r.Damage.Rolls[3].Total)
			},
		},
		{
			name: "melf's acid arrow: 2d4 repeated 1 + level/3 rounds",
			slot: slot("melfs_acid_arrow", "Melf's Acid Arrow", 2), dice: []int{1, 1, 2, 2, 3, 3, 4, 4, 1, 2, 1, 1},
			wantDmg: &castsvc.DamageResult{Dice: "2d4", Type: "acid", Instances: 1, Rounds: 6, Total: 2 + 4 + 6 + 8 + 3 + 2},
			// ADR 0004 step 20: on someone else, it lasts 1 + 15/3 rounds.
			wantRow: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Melf's Acid Arrow", SpellID: "melfs_acid_arrow", Duration: 6, OnOther: true},
		},
		{
			name: "fist of stone: STR 18/00 for the fist only, shown not applied",
			slot: slot("fist_of_stone", "Fist of Stone", 1), textOnly: castsvc.TextOnlyByHand,
			// ADR 0004 step 20.4: a row with no effects counts its rounds down.
			wantRow: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Fist of Stone", SpellID: "fist_of_stone", Duration: 15},
			check: func(t *testing.T, r castsvc.CastResult) {
				assert.Equal(t, []castsvc.Untracked{{Key: "str_set", Value: 18}}, r.Untracked)
				assert.Nil(t, r.Buff.Buff.Effects.StrBonus, "never raises STR for every attack")
			},
		},
		{
			name: "utility spell shows its text only",
			slot: slot("identify", "Identify", 1), textOnly: castsvc.TextOnlyUtility,
			wantRow: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Identify", SpellID: "identify", Duration: 15},
		},
		{
			name: "low-confidence spell shows its text only",
			slot: slot("tashas_uncontrollable_hideous_laughter", "Tasha's Uncontrollable Hideous Laughter", 2), textOnly: castsvc.TextOnlyLowConfidence,
			wantRow: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Tasha's Uncontrollable Hideous Laughter", SpellID: "tashas_uncontrollable_hideous_laughter", Duration: 15, OnOther: true},
		},
		{
			name: "slot saved before preparation: id from the name",
			slot: spellsvc.SpellSlot{Level: 4, PreparedSpellName: "Stoneskin"}, dice: []int{4},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Stoneskin", SpellID: "stoneskin", Charges: 11},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.dice...)
			before := []spellsvc.SpellSlot{slot("sleep", "Sleep", 1), tt.slot}
			f.prepared(before...)

			r, err := f.svc.Cast(context.Background(), charID, 1, castsvc.CastRequest{OnSelf: tt.onSelf})
			require.NoError(t, err)
			assert.Empty(t, f.dice.vals, "every queued die is rolled")
			assert.Equal(t, 1, f.tx.calls)

			// The slot is spent and logged.
			require.Len(t, f.saved, 1)
			assert.True(t, f.saved[0][1].Used)
			assert.False(t, f.saved[0][0].Used)
			assert.Equal(t, f.saved[0], r.Slots)
			assert.Equal(t, castsvc.SourceCast, r.Source)
			assert.Equal(t, bardLevel, r.CasterLevel)
			require.Len(t, f.entries, 1)
			e := f.entries[0]
			assert.Equal(t, actionlog.KindCast, e.Kind)
			assert.Equal(t, int64(1), r.EntryID)
			wantSnap, err := prepsvc.SlotsSnapshot(before, f.saved[0])
			require.NoError(t, err)
			assert.Equal(t, wantSnap, e.Snapshots[0])

			assert.Equal(t, tt.textOnly, r.TextOnly)
			if tt.wantBuff != nil {
				require.Len(t, f.added, 1)
				assert.Equal(t, *tt.wantBuff, f.added[0])
				assert.Equal(t, *tt.wantBuff, r.Buff.Buff)
				assert.True(t, r.Buff.Applied)
				assert.Equal(t, []string{prepsvc.StateKey, buffsvc.StateKeyBuffs}, keys(e.Snapshots))
			} else if tt.wantRow != nil {
				require.Len(t, f.added, 1)
				assert.Equal(t, *tt.wantRow, f.added[0])
				require.NotNil(t, r.Buff)
				assert.Equal(t, buffsAdded, r.Buff.Buff.ID)
				assert.Equal(t, !tt.wantRow.OnOther, r.Buff.Applied)
				assert.Equal(t, tt.wantRow.OnOther, r.Buff.OnOther)
				assert.Equal(t, []string{prepsvc.StateKey, buffsvc.StateKeyBuffs}, keys(e.Snapshots))
			} else {
				assert.Empty(t, f.added)
				assert.Equal(t, []string{prepsvc.StateKey}, keys(e.Snapshots))
			}
			if tt.wantDmg != nil {
				require.NotNil(t, r.Damage)
				got := *r.Damage
				got.Rolls = nil
				assert.Equal(t, *tt.wantDmg, got)
			} else {
				assert.Nil(t, r.Damage)
			}
			if tt.check != nil {
				tt.check(t, r)
			}
		})
	}
}

// A cast marks the chosen slot used and no other, even when two slots hold
// the same spell, and writes the list once.
func TestCast_ConsumesExactlyTheChosenSlot(t *testing.T) {
	f := newFixture(t)
	f.prepared(
		slot("alarm", "Alarm", 1),
		slot("fireball", "Fireball", 3),
		slot("fireball", "Fireball", 3),
		slot("haste", "Haste", 3),
	)
	// Fireball is 10d6 at level 15: ten distinct rolls.
	f.dice.vals = []int{1, 2, 3, 4, 5, 6, 1, 2, 3, 4}
	res, err := f.svc.Cast(context.Background(), charID, 2, castsvc.CastRequest{})
	require.NoError(t, err)

	require.Len(t, f.saved, 1, "the slot list is written once")
	used := []bool{}
	for _, s := range f.saved[0] {
		used = append(used, s.Used)
	}
	assert.Equal(t, []bool{false, false, true, false}, used)
	assert.Equal(t, used, usedFlags(res.Slots))
	assert.Empty(t, f.dice.vals, "every damage die was rolled once")
	require.Len(t, f.entries, 1, "one entry per cast")
}

func usedFlags(slots []spellsvc.SpellSlot) []bool {
	out := []bool{}
	for _, s := range slots {
		out = append(out, s.Used)
	}
	return out
}

func TestCast_SlotErrors(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  error
	}{
		{"used slot", 0, spellsvc.ErrSlotAlreadyUsed},
		{"negative", -1, spellsvc.ErrInvalidSlotIndex},
		{"past end", 1, spellsvc.ErrInvalidSlotIndex},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			used := slot("fireball", "Fireball", 3)
			used.Used = true
			f.prepared(used)
			_, err := f.svc.Cast(context.Background(), charID, tt.index, castsvc.CastRequest{})
			assert.ErrorIs(t, err, tt.want)
			assert.Empty(t, f.saved)
			assert.Empty(t, f.entries)
		})
	}
}

// A party wizard casts Strength on the Bard: the duration follows their
// level, the gain is the Bard's class group die (rogue 1d6), capped at 18.
func TestReceive(t *testing.T) {
	tests := []struct {
		name     string
		req      castsvc.ReceiveRequest
		dice     []int
		wantBuff *buffsvc.BuffEffect
		textOnly castsvc.TextOnly
		wantErr  error
	}{
		{
			name: "strength from a level 9 wizard",
			req:  castsvc.ReceiveRequest{SpellID: "strength", CasterLevel: 9}, dice: []int{6},
			wantBuff: &buffsvc.BuffEffect{
				ID: buffsAdded, Name: "Strength", SpellID: "strength", Duration: 540,
				Effects: buffsvc.BuffEffects{StrBonus: intPtr(6), StrMax: intPtr(18)},
			},
		},
		{
			name: "improved strength: rogue 1d6+4, max 23",
			req:  castsvc.ReceiveRequest{SpellID: "improved_strength", CasterLevel: 12}, dice: []int{2},
			wantBuff: &buffsvc.BuffEffect{
				ID: buffsAdded, Name: "Improved Strength", SpellID: "improved_strength", Duration: 12,
				Effects: buffsvc.BuffEffects{StrBonus: intPtr(6), StrMax: intPtr(23)},
			},
		},
		{
			name:     "haste received (area) lands on the Bard",
			req:      castsvc.ReceiveRequest{SpellID: "haste", CasterLevel: 7},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Haste", SpellID: "haste", Duration: 10, Effects: buffsvc.BuffEffects{Initiative: intPtr(-2)}},
		},
		{
			name: "stoneskin received at the caster's level",
			req:  castsvc.ReceiveRequest{SpellID: "stoneskin", CasterLevel: 10}, dice: []int{2},
			wantBuff: &buffsvc.BuffEffect{ID: buffsAdded, Name: "Stoneskin", SpellID: "stoneskin", Charges: 7},
		},
		{
			name: "a spell outside the effects seed (priest) is text only",
			req:  castsvc.ReceiveRequest{SpellID: "bless", CasterLevel: 5}, textOnly: castsvc.TextOnlyNoEffect,
		},
		{
			// The Priest spell shares its name with the Wizard one but has its own id: it gets no
			// effect (and no buff) from the Wizard spell's entry.
			name: "a Priest spell named like a Wizard spell is text only",
			req:  castsvc.ReceiveRequest{SpellID: "detect_magic_priest", CasterLevel: 9}, textOnly: castsvc.TextOnlyNoEffect,
		},
		{name: "self-only spell cannot be received", req: castsvc.ReceiveRequest{SpellID: "mirror_image", CasterLevel: 9}, wantErr: domain.ErrInvalidInput},
		{name: "fist of stone cannot be received", req: castsvc.ReceiveRequest{SpellID: "fist_of_stone", CasterLevel: 9}, wantErr: domain.ErrInvalidInput},
		{name: "unknown spell", req: castsvc.ReceiveRequest{SpellID: "no_such_spell", CasterLevel: 5}, wantErr: domain.ErrNotFound},
		{name: "no spell id", req: castsvc.ReceiveRequest{CasterLevel: 5}, wantErr: domain.ErrInvalidInput},
		{name: "caster level 0", req: castsvc.ReceiveRequest{SpellID: "strength"}, wantErr: domain.ErrInvalidInput},
		{name: "caster level 41", req: castsvc.ReceiveRequest{SpellID: "strength", CasterLevel: 41}, wantErr: domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.dice...)
			r, err := f.svc.Receive(context.Background(), charID, tt.req)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, f.entries)
				return
			}
			require.NoError(t, err)
			assert.Empty(t, f.dice.vals)
			assert.Equal(t, castsvc.SourceReceived, r.Source)
			assert.Equal(t, tt.req.CasterLevel, r.CasterLevel)
			assert.Nil(t, r.SlotIndex)
			assert.Equal(t, tt.textOnly, r.TextOnly)
			require.Len(t, f.entries, 1, "one log entry")
			if tt.wantBuff == nil {
				assert.Empty(t, f.added)
				assert.Empty(t, f.entries[0].Snapshots)
				return
			}
			require.Len(t, f.added, 1)
			assert.Equal(t, *tt.wantBuff, f.added[0])
			assert.Equal(t, []string{buffsvc.StateKeyBuffs}, keys(f.entries[0].Snapshots), "no slot used")
		})
	}
}

func TestReceive_EnteredRollTotals(t *testing.T) {
	ctx := context.Background()
	t.Run("ability gain and duration", func(t *testing.T) {
		f := newFixture(t)
		req := castsvc.ReceiveRequest{SpellID: "strength", CasterLevel: 9, Preview: true}

		preview, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		require.NotNil(t, preview.NextRoll)
		assert.Equal(t, castsvc.RollPrompt{Kind: "ability", Detail: "str", Formula: "1d6", Min: 1, Max: 6}, *preview.NextRoll)

		req.RollTotals = []int{4}
		preview, err = f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Nil(t, preview.NextRoll)
		assert.Empty(t, f.added)
		assert.Empty(t, f.entries)

		req.Preview = false
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		require.Len(t, f.added, 1)
		require.Len(t, f.entries, 1)
		assert.Equal(t, 540, f.added[0].Duration)
		assert.Equal(t, intPtr(4), f.added[0].Effects.StrBonus)
		assert.Equal(t, intPtr(18), f.added[0].Effects.StrMax)
		assert.Equal(t, &castsvc.Roll{Formula: "1d6", Total: 4, Entered: true}, res.Buff.StrGain)
		assert.Contains(t, string(f.entries[0].Payload), `"strGainRoll":{"formula":"1d6","dice":[],"total":4,"entered":true}`)
	})

	t.Run("charges and invalid totals", func(t *testing.T) {
		f := newFixture(t)
		req := castsvc.ReceiveRequest{SpellID: "stoneskin", CasterLevel: 10}
		for _, totals := range [][]int{{}, {10}, {8, 8}} {
			req.RollTotals = totals
			_, err := f.svc.Receive(ctx, charID, req)
			require.ErrorIs(t, err, castsvc.ErrReceivedRolls)
		}
		assert.Empty(t, f.added)
		assert.Empty(t, f.entries)

		req.RollTotals = []int{8}
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		require.Len(t, f.added, 1)
		assert.Equal(t, 8, f.added[0].Charges)
		assert.True(t, res.Buff.Charges.Entered)
	})

	t.Run("fixed charges do not prompt or write during preview", func(t *testing.T) {
		effects, err := spelleffectsadpt.Parse([]byte(`[
			{"id":"capped_ward","name":"Capped ward","level":2,"kind":"buff","confidence":"high",
			"target":"self_or_other","duration":{"kind":"rounds","rounds":"3*level"},
			"charges":{"count":"min(8,1d4+level/3)","unit":"images"}}
		]`), testGroups)
		require.NoError(t, err)
		f := newFixtureWith(t, effects)
		req := castsvc.ReceiveRequest{SpellID: "capped_ward", CasterLevel: 21, Preview: true}
		preview, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Nil(t, preview.NextRoll)
		assert.False(t, preview.Buff.Applied)
		assert.Empty(t, f.added)
		assert.Empty(t, f.entries)

		req.Preview, req.RollTotals = false, []int{}
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Equal(t, 8, res.Buff.Buff.Charges)
	})

	t.Run("scaled duration only accepts attainable totals", func(t *testing.T) {
		effects, err := spelleffectsadpt.Parse([]byte(`[
			{"id":"fly","name":"Fly","level":3,"kind":"utility","confidence":"high",
			"target":"self_or_other","duration":{"kind":"rounds","rounds":"10*level+10*1d6"}}
		]`), testGroups)
		require.NoError(t, err)
		f := newFixtureWith(t, effects)
		req := castsvc.ReceiveRequest{SpellID: "fly", CasterLevel: 5, RollTotals: []int{61}}
		_, err = f.svc.Receive(ctx, charID, req)
		require.ErrorIs(t, err, castsvc.ErrReceivedRolls)
		assert.Empty(t, f.added)
		assert.Empty(t, f.entries)

		req.RollTotals = []int{70}
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Equal(t, 70, res.Buff.Buff.Duration)
	})

	t.Run("damage parts", func(t *testing.T) {
		f := newFixture(t)
		req := castsvc.ReceiveRequest{
			SpellID: forceMissiles.SpellID, CasterLevel: 10, RollTotals: []int{8}, Preview: true,
		}
		preview, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		require.NotNil(t, preview.NextRoll)
		assert.Equal(t, 2, preview.NextRoll.Instance)
		assert.Equal(t, 1, preview.NextRoll.Part)
		assert.Empty(t, f.entries)

		req.RollTotals, req.Preview = []int{8, 4}, false
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Equal(t, 32, res.Damage.Total)
		assert.Equal(t, intPtr(12), res.Damage.TotalOnSave)
	})

	t.Run("damage steps and rolled duration", func(t *testing.T) {
		f := newFixture(t)
		req := castsvc.ReceiveRequest{
			SpellID: incendiaryCloud.SpellID, CasterLevel: 2, RollTotals: []int{4, 7, 3}, Preview: true,
		}
		preview, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		require.NotNil(t, preview.NextRoll)
		assert.Equal(t, "duration", preview.NextRoll.Kind)
		assert.Empty(t, f.added)

		req.RollTotals, req.Preview = []int{4, 7, 3, 9}, false
		res, err := f.svc.Receive(ctx, charID, req)
		require.NoError(t, err)
		assert.Equal(t, 14, res.Damage.Total)
		assert.Equal(t, 9, res.Buff.Buff.Duration)
		assert.True(t, res.Buff.Duration.Entered)
	})

	t.Run("heal", func(t *testing.T) {
		f := healFixture(t, 15)
		res, err := f.svc.Receive(ctx, charID, castsvc.ReceiveRequest{
			SpellID: "cure_by_level", CasterLevel: 9, RollTotals: []int{12},
		})
		require.NoError(t, err)
		assert.Equal(t, intPtr(17), res.Heal.HPAfter)
		assert.True(t, res.Heal.Roll.Entered)
		require.Len(t, f.entries, 2)
		assert.Equal(t, 12, f.entries[1].HPDelta)
		assert.Contains(t, string(f.entries[1].Payload), `"constant":9,"total":12,"entered":true`)
	})
}

func TestReceive_LogPayload(t *testing.T) {
	f := newFixture(t, 4)
	_, err := f.svc.Receive(context.Background(), charID, castsvc.ReceiveRequest{SpellID: "strength", CasterLevel: 9})
	require.NoError(t, err)
	e := f.entries[0]
	assert.Empty(t, e.Summary, "the UI words the cast from its payload")
	var p map[string]any
	require.NoError(t, json.Unmarshal(e.Payload, &p))
	assert.NotContains(t, p, "note", "the catalog's English note stays out of the ledger")
	assert.Equal(t, map[string]any{
		"action": "received", "spellId": "strength", "spell": "Strength", "casterLevel": float64(9),
		"buff": map[string]any{
			"name": "Strength", "rounds": float64(540), "strGain": float64(4), "applied": true, "id": "added-buff",
			"durationRoll": map[string]any{"formula": "60*level", "dice": []any{}, "total": float64(540)},
			"strGainRoll":  map[string]any{"formula": "1d6", "dice": []any{map[string]any{"sides": float64(6), "value": float64(4)}}, "total": float64(4)},
			"effects":      map[string]any{"str_bonus": float64(4), "str_max": float64(18)},
		},
		"level": float64(2), "kind": "buff", "confidence": "high", "target": "self_or_other", "untracked": []any{},
	}, p)
}

// The payload records the dice each damage instance threw and the save, so an older cast shows them after a reload.
func TestCast_LogPayloadHoldsTheDiceUsed(t *testing.T) {
	t.Run("fireball: ten d6 and the save", func(t *testing.T) {
		f := newFixture(t, 6, 5, 4, 3, 2, 1, 6, 5, 4, 3)
		f.prepared(slot("fireball", "Fireball", 3))
		_, err := f.svc.Cast(context.Background(), charID, 0, castsvc.CastRequest{})
		require.NoError(t, err)
		assert.Empty(t, f.dice.vals, "no die beyond the ten queued")
		var p map[string]any
		require.NoError(t, json.Unmarshal(f.entries[0].Payload, &p))
		assert.Equal(t, map[string]any{"type": "spell", "effect": "half"}, p["save"])
		dmg := p["damage"].(map[string]any)
		assert.Equal(t, "(min(level,10))d6", dmg["dice"])
		rolls := dmg["rolls"].([]any)
		require.Len(t, rolls, 1)
		roll := rolls[0].(map[string]any)
		assert.Equal(t, float64(39), roll["total"])
		var got []float64
		for _, d := range roll["dice"].([]any) {
			dm := d.(map[string]any)
			assert.Equal(t, float64(6), dm["sides"])
			got = append(got, dm["value"].(float64))
		}
		assert.Equal(t, []float64{6, 5, 4, 3, 2, 1, 6, 5, 4, 3}, got, "the values the roll threw, in order")
	})
	t.Run("magic missile: one roll per missile", func(t *testing.T) {
		f := newFixture(t, 1, 2, 3, 4, 1)
		f.prepared(slot("magic_missile", "Magic Missile", 1))
		_, err := f.svc.Cast(context.Background(), charID, 0, castsvc.CastRequest{})
		require.NoError(t, err)
		assert.JSONEq(t, `{"total":16,"type":"force","dice":"1d4+1","instances":5,"rounds":1,"rolls":[
			{"formula":"1d4+1","dice":[{"sides":4,"value":1}],"total":2},
			{"formula":"1d4+1","dice":[{"sides":4,"value":2}],"total":3},
			{"formula":"1d4+1","dice":[{"sides":4,"value":3}],"total":4},
			{"formula":"1d4+1","dice":[{"sides":4,"value":4}],"total":5},
			{"formula":"1d4+1","dice":[{"sides":4,"value":1}],"total":2}]}`,
			string(payloadField(t, f.entries[0].Payload, "damage")))
	})
}

func payloadField(t *testing.T, raw json.RawMessage, key string) json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &m))
	require.Contains(t, m, key)
	return m[key]
}

func TestCast_BuffErrorAborts(t *testing.T) {
	f := newFixture(t)
	boom := errors.New("boom")
	buffs := mocks.NewMockBuffs(t)
	buffs.EXPECT().Add(mock.Anything, charID, mock.Anything).Return(buffsvc.BuffEffect{}, actionlog.Snapshot{}, boom)
	chars := mocks.NewMockCharacters(t)
	chars.EXPECT().View(mock.Anything, charID).Return(viewtest.Single("bard", bardLevel), nil)
	svc, err := castsvc.New(castsvc.Deps{
		Slots: f.slots, Effects: catalog(t), Texts: f.texts, Buffs: buffs, Initiative: f.initiative, Items: f.items, Attacks: f.attacks,
		Characters: chars, Dice: f.dice, Log: mocks.NewMockLog(t), Tx: f.tx,
	})
	require.NoError(t, err)
	f.prepared(slot("haste", "Haste", 3))
	_, err = svc.Cast(context.Background(), charID, 0, castsvc.CastRequest{})
	assert.ErrorIs(t, err, boom, "the transaction rolls the slot back")
}

// The damage served for a spell is what a cast of it rolls: the same number
// of rolls (instances x rounds), each of the same dice (each step's, for a
// damage made of steps), and the same constant.
func TestDamageAt_IsWhatACastRolls(t *testing.T) {
	tests := []struct {
		slot spellsvc.SpellSlot
		mode string // the cast-time mode cast and served (ADR 0008 step 14)
		want spelleffectsvc.DamageAt
	}{
		{slot("fireball", "Fireball", 3), "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 10, Sides: 6}}},
			Instances: formula.Sum{Constant: 1}, Rounds: formula.Sum{Constant: 1}, Type: "fire",
		}},
		{slot("magic_missile", "Magic Missile", 1), "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 1, Sides: 4}}, Constant: 1},
			Instances: formula.Sum{Constant: 5}, Rounds: formula.Sum{Constant: 1}, Type: "force",
		}},
		{slot("melfs_acid_arrow", "Melf's Acid Arrow", 2), "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 2, Sides: 4}}},
			Instances: formula.Sum{Constant: 1}, Rounds: formula.Sum{Constant: 6}, Type: "acid",
		}},
		// ADR 0008 step 13: a damage made of parts serves each part, and a
		// cast rolls each part of each instance.
		{forceMissiles, "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 2, Sides: 4}}, Constant: bardLevel},
			Instances: formula.Sum{Constant: 3}, Rounds: formula.Sum{Constant: 1}, Type: "force",
			Parts: []spelleffectsvc.DamagePartAt{
				{Dice: formula.Sum{Dice: []formula.Dice{{Count: 2, Sides: 4}}}, Save: spelleffectsvc.SaveNone},
				{Dice: formula.Sum{Constant: bardLevel}, Save: spelleffectsvc.SaveNegates},
			},
		}},
		// ADR 0008 step 14: each mode serves the damage a cast in it rolls;
		// the spell's own served damage is the default mode's.
		{meteorSwarm, "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 10, Sides: 4}}},
			Instances: formula.Sum{Constant: 4}, Rounds: formula.Sum{Constant: 1}, Type: "fire",
		}},
		{meteorSwarm, "small_spheres", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 5, Sides: 4}}},
			Instances: formula.Sum{Constant: 8}, Rounds: formula.Sum{Constant: 1}, Type: "fire",
		}},
		{wallOfIce, "ice_sheet", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Dice: formula.Sum{Dice: []formula.Dice{{Count: 3, Sides: 10}}},
			Instances: formula.Sum{Constant: 1}, Rounds: formula.Sum{Constant: 1}, Type: "cold",
		}},
		// ADR 0008 step 15: a damage made of dice steps serves every step, and
		// a cast rolls each one, numbered, a step without damage rolling none.
		{vitriolicSphere, "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Instances: formula.Sum{Constant: 1}, Rounds: formula.Sum{Constant: 6}, Type: "acid",
			StepsPer: spelleffectsvc.StepPerRound, Steps: stepsOf(4, 12, 10, 8, 6, 4, 2),
		}},
		{incendiaryCloud, "", spelleffectsvc.DamageAt{
			CasterLevel: bardLevel, Instances: formula.Sum{Constant: 1}, Rounds: formula.Sum{Constant: 5}, Type: "fire",
			StepsPer: spelleffectsvc.StepPerRound, Steps: []spelleffectsvc.DamageStepAt{
				{Step: 1},
				{Step: 2},
				{Step: 3, Dice: formula.Sum{Dice: []formula.Dice{{Count: bardLevel, Sides: 2}}}},
				{Step: 4, Dice: formula.Sum{Dice: []formula.Dice{{Count: bardLevel, Sides: 4}}}},
				{Step: 5, Dice: formula.Sum{Dice: []formula.Dice{{Count: bardLevel, Sides: 2}}}},
			},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.slot.SpellID+" "+tt.mode, func(t *testing.T) {
			f := newFixture(t)
			got, err := f.svc.DamageAt(context.Background(), tt.slot.SpellID, bardLevel)
			require.NoError(t, err)
			if tt.mode != "" {
				modes, err := f.svc.ModesAt(context.Background(), tt.slot.SpellID, bardLevel)
				require.NoError(t, err)
				i := slices.IndexFunc(modes, func(m spelleffectsvc.ModeAt) bool { return m.Key == tt.mode })
				require.GreaterOrEqual(t, i, 0, "mode %s served", tt.mode)
				got = modes[i].Damage
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.want, *got)

			// Every die shows 1: each roll totals its dice count plus the constant.
			count := func(s formula.Sum) int {
				n := 0
				for _, g := range s.Dice {
					n += g.Count
				}
				return n
			}
			rolls := got.Instances.Constant * got.Rounds.Constant
			// The served dice of each roll: one instance repeated, or each step.
			served := make([]formula.Sum, rolls)
			for i := range served {
				served[i] = got.Dice
			}
			if got.Steps != nil {
				require.Len(t, got.Steps, rolls, "the steps are the rolls")
				for i, st := range got.Steps {
					served[i] = st.Dice
				}
			}
			n := 0
			for _, s := range served {
				n += count(s)
			}
			// ADR 0004 step 20: a spell that lasts rounds also rolls its row's.
			if e, ok := catalog(t).Get(tt.slot.SpellID); ok && e.Duration.Rounds != nil {
				rounds, err := e.Duration.Rounds.Expand(bardLevel)
				require.NoError(t, err)
				n += count(rounds)
			}
			f.dice.vals = make([]int, n)
			for i := range f.dice.vals {
				f.dice.vals[i] = 1
			}
			f.prepared(tt.slot)
			res, err := f.svc.Cast(context.Background(), charID, 0, castsvc.CastRequest{Mode: tt.mode})
			require.NoError(t, err)
			require.Len(t, res.Damage.Rolls, rolls)
			for i, r := range res.Damage.Rolls {
				assert.Equal(t, count(served[i])+served[i].Constant, r.Total, "roll %d", i)
				if got.Steps != nil {
					assert.Equal(t, got.Steps[i].Step, r.Step, "roll %d is its step", i)
				}
				require.Len(t, r.Parts, len(got.Parts), "one roll per served part")
				for i, p := range got.Parts {
					want := p.Dice.Constant
					for _, g := range p.Dice.Dice {
						want += g.Count
					}
					assert.Equal(t, want, r.Parts[i].Total, "part %d", i)
				}
			}
			assert.Empty(t, f.dice.vals, "every served die is rolled")
		})
	}
}

func TestDamageAt_NoneAndBounds(t *testing.T) {
	f := newFixture(t)
	got, err := f.svc.DamageAt(context.Background(), "alarm", bardLevel)
	require.NoError(t, err)
	assert.Nil(t, got, "a utility spell rolls no damage")
	got, err = f.svc.DamageAt(context.Background(), "tashas_uncontrollable_hideous_laughter", bardLevel)
	require.NoError(t, err)
	assert.Nil(t, got, "a low-confidence spell rolls no damage")
	got, err = f.svc.DamageAt(context.Background(), "no_such_spell", bardLevel)
	require.NoError(t, err)
	assert.Nil(t, got, "no effect entry")
	modes, err := f.svc.ModesAt(context.Background(), "fireball", bardLevel)
	require.NoError(t, err)
	assert.Nil(t, modes, "a spell without modes")
	for _, level := range []int{0, castsvc.MaxCasterLevel + 1} {
		_, err = f.svc.DamageAt(context.Background(), "fireball", level)
		require.ErrorIs(t, err, domain.ErrInvalidInput, "level %d", level)
		_, err = f.svc.ModesAt(context.Background(), "wall_of_ice", level)
		require.ErrorIs(t, err, domain.ErrInvalidInput, "level %d", level)
	}
}

// wearsNothing reports whether one of caster's classes allows no body armour,
// so that a cast reads its pieces (ADR 0042 step 16.2).
func wearsNothing(caster charactersvc.View) bool {
	for _, e := range caster.Entries {
		if e.NoArmour {
			return true
		}
	}
	return false
}

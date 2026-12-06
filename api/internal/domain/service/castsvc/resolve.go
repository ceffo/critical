package castsvc

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ceffo/critical/api/internal/domain/service/buffsvc"
	"github.com/ceffo/critical/api/internal/domain/service/spelleffectsvc"
	"github.com/ceffo/critical/api/pkg/formula"
)

// rollDamage rolls a damage entry at the caster level: the dice of the
// level's row, once per instance, every round it repeats. A damage made of
// parts rolls each part of each instance once, in the data's order (ADR 0008
// step 13). d is the entry's damage, or the damage of the cast-time mode
// picked (ADR 0008 step 14).
func (r effectRoller) rollDamage(e spelleffectsvc.Entry, d *spelleffectsvc.Damage) (*DamageResult, error) {
	if d.Steps != nil {
		return r.rollDamageSteps(d)
	}
	if len(d.Parts) > 0 {
		return r.rollDamageParts(e, d)
	}
	dice := d.DiceAt(r.level)
	if dice == nil {
		return nil, fmt.Errorf("no damage dice at caster level %d", r.level)
	}
	out := &DamageResult{Dice: dice.String(), Type: d.Type, Instances: 1, Rounds: 1}
	if err := r.rollRepeats(d, out); err != nil {
		return nil, err
	}
	for round := 1; round <= out.Rounds; round++ {
		for instance := 1; instance <= out.Instances; instance++ {
			roll, err := r.roll(dice, RollPrompt{Kind: "damage", Round: round, Instance: instance})
			if err != nil {
				return nil, err
			}
			out.Rolls = append(out.Rolls, roll)
			out.Total += roll.Total
		}
	}
	return out, nil
}

// rollDamageSteps rolls a damage made of dice steps (ADR 0008 step 15): every
// step DamageSteps.At serves at the level, once, in order, each roll keeping
// its step number; a step without damage rolls nothing (total 0). The steps
// are the rounds or the instances.
func (r effectRoller) rollDamageSteps(d *spelleffectsvc.Damage) (*DamageResult, error) {
	steps, err := d.Steps.At(r.level)
	if err != nil {
		return nil, err
	}
	out := &DamageResult{Type: d.Type, Instances: 1, Rounds: 1, StepsPer: d.Steps.Per}
	if d.Steps.Per == spelleffectsvc.StepPerRound {
		out.Rounds = len(steps)
	} else {
		out.Instances = len(steps)
	}
	for _, st := range steps {
		f := d.Steps.FormulaOf(st.Step)
		prompt := RollPrompt{Kind: "damage", Step: st.Step}
		if d.Steps.Per == spelleffectsvc.StepPerRound {
			prompt.Round = st.Step
		} else {
			prompt.Instance = st.Step
		}
		roll, err := r.roll(f, prompt)
		if err != nil {
			return nil, err
		}
		out.Rolls = append(out.Rolls, roll)
		out.Total += roll.Total
	}
	return out, nil
}

// rollRepeats rolls the number of instances and of rounds into out.
func (r effectRoller) rollRepeats(d *spelleffectsvc.Damage, out *DamageResult) error {
	if d.Instances != nil {
		n, err := r.roll(d.Instances, RollPrompt{Kind: "instances"})
		if err != nil {
			return err
		}
		out.Instances = spelleffectsvc.InstanceCount(n.Total)
	}
	if d.Rounds != nil {
		n, err := r.roll(d.Rounds, RollPrompt{Kind: "damageRounds"})
		if err != nil {
			return err
		}
		out.Rounds = spelleffectsvc.RoundCount(n.Total)
	}
	return nil
}

// rollDamageParts rolls a damage made of parts: every instance rolls each
// part once; the instance roll adds the parts up. TotalOnSave leaves out the
// parts a save negates.
func (r effectRoller) rollDamageParts(e spelleffectsvc.Entry, d *spelleffectsvc.Damage) (*DamageResult, error) {
	dice := make([]*formula.Formula, len(d.Parts))
	out := &DamageResult{Type: d.Type, Instances: 1, Rounds: 1, Parts: make([]DamagePart, len(d.Parts))}
	formulas := make([]string, len(d.Parts))
	for i, p := range d.Parts {
		if dice[i] = p.DiceAt(r.level); dice[i] == nil {
			return nil, fmt.Errorf("no damage dice for part %d at caster level %d", i+1, r.level)
		}
		formulas[i] = dice[i].String()
		out.Parts[i] = DamagePart{Formula: formulas[i], Save: e.PartSave(p)}
	}
	out.Dice = strings.Join(formulas, "+")
	if err := r.rollRepeats(d, out); err != nil {
		return nil, err
	}
	onSave := 0
	for round := 1; round <= out.Rounds; round++ {
		for instance := 1; instance <= out.Instances; instance++ {
			inst := Roll{Formula: out.Dice}
			for i, f := range dice {
				roll, err := r.roll(f, RollPrompt{Kind: "damage", Round: round, Instance: instance, Part: i + 1})
				if err != nil {
					return nil, err
				}
				inst.Parts = append(inst.Parts, roll)
				inst.Dice = append(inst.Dice, roll.Dice...)
				inst.Total += roll.Total
				if out.Parts[i].Save != spelleffectsvc.SaveNegates {
					onSave += roll.Total
				}
			}
			out.Rolls = append(out.Rolls, inst)
			out.Total += inst.Total
		}
	}
	out.TotalOnSave = &onSave
	return out, nil
}

// trackedCharges are the charge units buffsvc counts down one hit at a time.
var trackedCharges = map[string]bool{"attacks": true, "images": true}

// rollBuff turns a buff entry into a buff on the character at the caster
// level, plus the effects the engine does not track. groups are the
// character's active class groups: they pick a by-group ability gain (ADR
// 0030 step 2; a multi-class character's, bestGroup).
// onOther is a buff the character casts on someone else: a by-group gain is
// not rolled then, since the group is the receiver's.
func (r effectRoller) rollBuff(e spelleffectsvc.Entry, groups []string, onOther bool) (*AppliedBuff, []Untracked, error) {
	// ADR 0004 step 17: the buff carries the spell's catalogue id so the
	// client names it in the player's language.
	out := &AppliedBuff{Buff: buffsvc.BuffEffect{Name: e.Name, SpellID: e.ID}}
	var untracked []Untracked

	if e.Duration.Kind == spelleffectsvc.DurationRounds && e.Duration.Rounds != nil {
		roll, err := r.roll(e.Duration.Rounds, RollPrompt{Kind: "duration"})
		if err != nil {
			return nil, nil, err
		}
		out.Duration = &roll
		out.Buff.Duration = max(roll.Total, 0)
	}
	if e.Charges != nil {
		roll, err := r.roll(e.Charges.Count, RollPrompt{Kind: "charges", Detail: e.Charges.Unit})
		if err != nil {
			return nil, nil, err
		}
		if trackedCharges[e.Charges.Unit] {
			out.Charges = &roll
			out.ChargeUnit = e.Charges.Unit
			out.Buff.Charges = max(roll.Total, 0)
		} else {
			untracked = append(untracked, Untracked{Key: "charges_" + e.Charges.Unit, Value: roll.Total})
		}
	}
	if e.Buff == nil {
		return out, untracked, nil
	}

	fx := &out.Buff.Effects
	for _, key := range sortedKeys(e.Buff.Modifiers) {
		roll, err := r.roll(e.Buff.Modifiers[key], RollPrompt{Kind: "modifier", Detail: key})
		if err != nil {
			return nil, nil, err
		}
		v := roll.Total
		// Conditional bonuses (vs evil, from the front) are not tracked:
		// the engine has no notion of the condition. A condition limited to
		// some modifiers (condition_keys) leaves the others applied.
		if e.Buff.Conditional(key) {
			untracked = append(untracked, Untracked{Key: key, Value: v, Condition: e.Buff.Condition})
		} else if !applyModifier(fx, key, v) {
			untracked = append(untracked, Untracked{Key: key, Value: v})
		}
	}
	for _, ability := range sortedKeys(e.Buff.AbilityGain) {
		g := e.Buff.AbilityGain[ability]
		byGroup := len(g.ByGroup) > 0 || len(g.MaxByGroup) > 0
		if onOther && byGroup {
			continue
		}
		// A by-group gain needs the class group; a gain that is the same
		// for everybody never does.
		if byGroup && len(groups) == 0 {
			return nil, nil, fmt.Errorf("spell %q: a by-group gain needs the character's class group", e.ID)
		}
		group, err := bestGroup(g, groups, r.level)
		if err != nil {
			return nil, nil, fmt.Errorf("spell %q: %w", e.ID, err)
		}
		f := g.Gain
		if gf, ok := g.ByGroup[group]; ok {
			f = gf
		}
		if f == nil {
			continue
		}
		roll, err := r.roll(f, RollPrompt{Kind: "ability", Detail: ability})
		if err != nil {
			return nil, nil, err
		}
		limit := g.Max
		if m, ok := g.MaxByGroup[group]; ok {
			limit = m
		}
		if ability == "str" && roll.Total > 0 {
			out.StrGain = &roll
			fx.StrBonus = ptr(roll.Total)
			if limit > 0 {
				fx.StrMax = ptr(limit)
			}
			continue
		}
		untracked = append(untracked, Untracked{Key: ability + "_gain", Value: roll.Total})
	}
	// Ability sets are shown, never applied: the only one (Fist of Stone,
	// STR 18/00) is for the fist alone and must not raise STR for every
	// attack (it would turn the Power Gem on).
	for _, ability := range sortedKeys(e.Buff.AbilitySet) {
		score, err := strconv.Atoi(strings.SplitN(e.Buff.AbilitySet[ability], "/", 2)[0])
		if err != nil {
			return nil, nil, fmt.Errorf("ability_set %s %q: %w", ability, e.Buff.AbilitySet[ability], err)
		}
		untracked = append(untracked, Untracked{Key: ability + "_set", Value: score})
	}
	return out, untracked, nil
}

// bestGroup is the group whose line of a by-group gain a character of
// groups uses: its only one, or for a multi-class character the best die
// (PHB Strength: "Multi-class characters use the best die"; ADR 0042): the
// highest maximum at the caster level, then the highest minimum, then the
// highest cap, then the first active entry's. A group without a line of its
// own takes the common gain, compared the same way.
func bestGroup(g spelleffectsvc.AbilityGain, groups []string, level int) (string, error) {
	if len(groups) <= 1 {
		if len(groups) == 0 {
			return "", nil
		}
		return groups[0], nil
	}
	type score struct{ hi, lo, limit int }
	best, bestAt := "", score{}
	for _, grp := range groups {
		f, ok := g.ByGroup[grp]
		if !ok {
			f = g.Gain
		}
		at := score{limit: g.Max}
		if m, ok := g.MaxByGroup[grp]; ok {
			at.limit = m
		}
		if f != nil {
			var err error
			if at.hi, err = f.Max(level); err != nil {
				return "", err
			}
			if at.lo, err = f.Min(level); err != nil {
				return "", err
			}
		}
		if best == "" || at.hi > bestAt.hi ||
			(at.hi == bestAt.hi && (at.lo > bestAt.lo || (at.lo == bestAt.lo && at.limit > bestAt.limit))) {
			best, bestAt = grp, at
		}
	}
	return best, nil
}

// applyModifier maps a seed modifier onto the buff effects the engine
// applies; false when it has no counterpart (or is 0).
func applyModifier(fx *buffsvc.BuffEffects, key string, v int) bool {
	if v == 0 {
		return false
	}
	switch key {
	case "to_hit":
		fx.ToHit = ptr(v)
	case "damage":
		fx.Damage = ptr(v)
	case "ac":
		fx.AC = ptr(v)
	case "ac_set":
		// "AC becomes N as if armoured" (the Armor spell, Spirit Armor): the
		// base_ac effect of ADR 0033 step 11.
		fx.BaseAC = ptr(v)
	case "save":
		fx.SaveBonus = ptr(v)
	case "initiative":
		// Haste -2 (ADR 0033 step 11): added to the initiative (ADR 0035
		// item 6).
		fx.Initiative = ptr(v)
	case "weapon_buff":
		if v < 1 {
			return false
		}
		fx.WeaponBuff = ptr(v)
	case "damage_multiplier_pct":
		// Enlarge: 100% + 10% per level multiplies the weapon damage roll.
		f := float64(v) / 100
		fx.SpellsBuff = &f
	default:
		return false
	}
	return true
}

// appliesToSelf decides whether a buff the Bard casts lands on him: always
// for self-only spells; else the player's choice, defaulting to the spell's
// (spelleffectsvc.Entry.DefaultOnSelf: self or other and friendly areas on
// him, hostile areas and others' spells not).
func appliesToSelf(e spelleffectsvc.Entry, onSelf *bool, level int) (bool, error) {
	if e.Target == spelleffectsvc.TargetSelf {
		return true, nil
	}
	if onSelf != nil {
		return *onSelf, nil
	}
	return e.DefaultOnSelf(level)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func ptr[T any](v T) *T { return &v }

package castsvc

import (
	"errors"
	"fmt"

	"github.com/ceffo/critical/api/pkg/formula"
)

// ErrReceivedRolls is a missing, surplus or out-of-range roll total.
var ErrReceivedRolls = errors.New("invalid totals for received spell")

// RollPrompt identifies one formula whose total the caster already rolled.
type RollPrompt struct {
	Kind     string
	Detail   string
	Round    int
	Instance int
	Part     int
	Step     int
	Formula  string
	Min      int
	Max      int
}

func (p *RollPrompt) Error() string {
	return "missing total for " + p.Kind + " (" + p.Formula + ")"
}

type rollInput struct {
	totals  []int
	preview bool
}

func (in *rollInput) isPreview() bool { return in != nil && in.preview }

func (in *rollInput) finish() error {
	if in != nil && len(in.totals) > 0 {
		return fmt.Errorf("%w: more totals than the spell requires", ErrReceivedRolls)
	}
	return nil
}

type effectRoller struct {
	dice  Dice
	level int
	input *rollInput
}

func (r effectRoller) roll(f *formula.Formula, prompt RollPrompt) (Roll, error) {
	out := Roll{Formula: f.String(), Step: prompt.Step}
	if r.input != nil {
		return r.enter(f, prompt, out)
	}
	total, err := f.EvalStep(r.level, out.Step, func(sides int) int {
		value := r.dice.RollDie(sides)
		out.Dice = append(out.Dice, DieRoll{Sides: sides, Value: value})
		return value
	})
	if err != nil {
		return Roll{}, fmt.Errorf("roll %s at level %d: %w", f, r.level, err)
	}
	out.Total = total
	return out, nil
}

func (r effectRoller) enter(f *formula.Formula, prompt RollPrompt, out Roll) (Roll, error) {
	var total *int
	if len(r.input.totals) > 0 {
		total = &r.input.totals[0]
	}
	lo, hi, attainable, err := f.CheckTotal(r.level, out.Step, total)
	if err != nil {
		return Roll{}, err
	}
	if lo == hi {
		out.Total = lo
		return out, nil
	}
	prompt.Formula, prompt.Min, prompt.Max = f.String(), lo, hi
	if total == nil {
		return Roll{}, &prompt
	}
	if !attainable {
		return Roll{}, fmt.Errorf("%w: %d is not a possible total for %s", ErrReceivedRolls, *total, f)
	}
	r.input.totals = r.input.totals[1:]
	out.Total, out.Entered = *total, true
	return out, nil
}

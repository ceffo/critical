package formula

import (
	"errors"
	"fmt"
	"slices"
)

// CheckTotal returns the bounds of attainable totals and whether total is one
// of them. A nil total asks only for the bounds. Dice occurrences are independent.
func (f *Formula) CheckTotal(level, step int, total *int) (lo, hi int, attainable bool, err error) {
	v := vars{level: level, step: step}
	if sum, err := expand(f.root, v); err == nil {
		lo, hi := sum.Constant, sum.Constant
		for _, d := range sum.Dice {
			lo += d.Count
			hi += d.Count * d.Sides
		}
		return lo, hi, total == nil || (*total >= lo && *total <= hi), nil
	} else if !errors.Is(err, ErrNotDiceSum) {
		return 0, 0, false, err
	}
	// Bound the work for nonlinear catalogue formulas. Ordinary dice sums
	// above need no enumeration, even for large pools.
	budget := 1_000_000
	values, err := outcomes(f.root, v, &budget)
	if err != nil {
		return 0, 0, false, fmt.Errorf("outcomes of %s: %w", f, err)
	}
	attainable = true
	if total != nil {
		_, attainable = slices.BinarySearch(values, *total)
	}
	return values[0], values[len(values)-1], attainable, nil
}

func outcomes(n node, v vars, budget *int) ([]int, error) {
	if !hasDice(n) {
		value, err := n.eval(v, noRoll)
		return []int{value}, err
	}
	switch n := n.(type) {
	case diceNode:
		counts, err := outcomes(n.count, v, budget)
		if err != nil {
			return nil, err
		}
		values := map[int]struct{}{}
		for _, count := range counts {
			if count < 0 || count > maxDice {
				return nil, fmt.Errorf("invalid number of dice (%d)", count)
			}
			width := n.sides - 1
			if width > 0 && count > (*budget-1)/width {
				return nil, errOutcomeBudget
			}
			*budget -= count*width + 1
			if *budget < 0 {
				return nil, errOutcomeBudget
			}
			for offset := 0; offset <= count*width; offset++ {
				values[count+offset] = struct{}{}
			}
		}
		return sortedValues(values), nil
	case negNode:
		values, err := outcomes(n.x, v, budget)
		for i := range values {
			values[i] = -values[i]
		}
		slices.Reverse(values)
		return values, err
	case binNode:
		return combineOutcomes(n.l, n.r, v, budget, func(a, b int) (int, error) {
			return (binNode{op: n.op, l: numNode(a), r: numNode(b)}).eval(v, noRoll)
		})
	case minMaxNode:
		return combineOutcomes(n.l, n.r, v, budget, func(a, b int) (int, error) {
			return (minMaxNode{isMax: n.isMax, l: numNode(a), r: numNode(b)}).eval(v, noRoll)
		})
	default:
		return nil, errors.New("unsupported dice expression")
	}
}

var errOutcomeBudget = errors.New("too many possible combinations")

func combineOutcomes(left, right node, v vars, budget *int, combine func(int, int) (int, error)) ([]int, error) {
	a, err := outcomes(left, v, budget)
	if err != nil {
		return nil, err
	}
	b, err := outcomes(right, v, budget)
	if err != nil {
		return nil, err
	}
	if len(a) > *budget/len(b) {
		return nil, errOutcomeBudget
	}
	*budget -= len(a) * len(b)
	values := map[int]struct{}{}
	for _, x := range a {
		for _, y := range b {
			value, err := combine(x, y)
			if err != nil {
				return nil, err
			}
			values[value] = struct{}{}
		}
	}
	return sortedValues(values), nil
}

func sortedValues(values map[int]struct{}) []int {
	out := make([]int, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	slices.Sort(out)
	return out
}

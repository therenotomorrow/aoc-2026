package aoc

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/therenotomorrow/aoc-2026/pkg/mathx"
)

type Day05 struct {
	buttons []string
}

func NewDay05(input string) Day05 {
	buttons := strings.Fields(input)

	return Day05{buttons: buttons}
}

func (d Day05) Star1() int {
	const maxPresses = 3

	allowAll := func(int) bool { return true }

	return d.solve(maxPresses, allowAll)
}

func (d Day05) Star2() int {
	const (
		maxPresses = 100
		maxDigits  = 10000
	)

	onlyFour := func(next int) bool { return next < maxDigits }

	return d.solve(maxPresses, onlyFour)
}

func (d Day05) solve(presses int, allow func(next int) bool) int {
	seen := make(map[int]bool)
	nums := make([]int, 1) // zero is the starting number

	for range presses {
		if len(nums) == 0 {
			break
		}

		var nextNums []int

		for _, curr := range nums {
			for _, button := range d.buttons {
				next := d.dispatch(curr, button)
				if !allow(next) || seen[next] {
					continue
				}

				seen[next] = true
				nextNums = append(nextNums, next)
			}
		}

		nums = nextNums
	}

	return mathx.Sum(slices.Collect(maps.Keys(seen))...)
}

func (d Day05) dispatch(curr int, button string) int {
	cmd := strings.Trim(button, "[]")

	if raw, ok := strings.CutPrefix(cmd, "*"); ok {
		return d.multiply(curr, mathx.MustAtoi(raw))
	}

	if raw, ok := strings.CutPrefix(cmd, "/"); ok {
		return d.divide(curr, mathx.MustAtoi(raw))
	}

	if from, into, ok := strings.Cut(cmd, "->"); ok {
		return d.replace(curr, from, into)
	}

	switch cmd {
	case "oct":
		return d.octal(curr)

	case "bksp":
		return d.backspace(curr)

	default:
		return d.append(curr, cmd)
	}
}

func (d Day05) append(curr int, raw string) int {
	if curr == 0 {
		return mathx.MustAtoi(raw)
	}

	return mathx.MustAtoi(strconv.Itoa(curr) + raw)
}

func (d Day05) multiply(curr, num int) int {
	return curr * num
}

func (d Day05) divide(curr, num int) int {
	return curr / num
}

func (d Day05) replace(curr int, from, into string) int {
	currStr := strconv.Itoa(curr)
	retStr := strings.ReplaceAll(currStr, from, into)

	return mathx.MustAtoi(retStr)
}

func (d Day05) octal(curr int) int {
	const (
		octBase = 8
		decBase = 10
	)

	ret := 0
	base := 1

	for curr > 0 {
		digit := curr % octBase
		ret += digit * base
		base *= decBase
		curr /= octBase
	}

	return ret
}

func (d Day05) backspace(curr int) int {
	const decBase = 10

	return curr / decBase
}

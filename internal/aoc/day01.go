package aoc

import (
	"strconv"
	"strings"

	"github.com/therenotomorrow/aoc-2026/pkg/errorx"
	"github.com/therenotomorrow/aoc-2026/pkg/mathx"
	"github.com/therenotomorrow/ex"
)

type Day01 struct {
	input []int
}

func NewDay01(input string) Day01 {
	ids := make([]int, 0)

	for line := range strings.FieldsSeq(input) {
		id, err := strconv.Atoi(line)
		if err != nil {
			ex.Panic(errorx.ErrInvalidInput.Because(err))
		}

		ids = append(ids, id)
	}

	return Day01{input: ids}
}

func (d Day01) Star1() int {
	return d.solve(func(a, b int) bool { return a > b })
}

func (d Day01) Star2() int {
	return d.solve(func(a, b int) bool { return a < b })
}

func (d Day01) topNotSet(val int) bool {
	return val == -1
}

func (d Day01) emptyTop3() []int {
	return []int{-1, -1, -1}
}

func (d Day01) fillBuckets() []int {
	const size = 1000

	buckets := make([]int, size)
	for _, id := range d.input {
		buckets[id]++
	}

	return buckets
}

func (d Day01) solve(predicate func(a, b int) bool) int {
	tops := d.emptyTop3()
	buckets := d.fillBuckets()

	for ident, cnt := range buckets {
		if cnt == 0 {
			continue
		}

		switch {
		case d.topNotSet(tops[0]) || predicate(cnt, buckets[tops[0]]):
			tops[2] = tops[1]
			tops[1] = tops[0]
			tops[0] = ident

		case d.topNotSet(tops[1]) || predicate(cnt, buckets[tops[1]]):
			tops[2] = tops[1]
			tops[1] = ident

		case d.topNotSet(tops[2]) || predicate(cnt, buckets[tops[2]]):
			tops[2] = ident
		}
	}

	return mathx.Mul(tops...)
}

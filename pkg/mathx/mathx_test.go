package mathx_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/therenotomorrow/aoc-2026/pkg/mathx"
)

func TestMulInt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "empty", nums: nil, want: 0},
		{name: "single", nums: []int{7}, want: 7},
		{name: "two", nums: []int{3, 4}, want: 12},
		{name: "many", nums: []int{1, 2, 3, 4, 5}, want: 120},
		{name: "with zero", nums: []int{5, 0, 9}, want: 0},
		{name: "negative", nums: []int{-2, 3}, want: -6},
		{name: "two negatives", nums: []int{-2, -3}, want: 6},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := mathx.Mul(test.nums...)

			assert.Equal(t, test.want, got)
		})
	}
}

func TestMulUint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []uint
		want uint
	}{
		{name: "empty", nums: nil, want: 0},
		{name: "single", nums: []uint{7}, want: 7},
		{name: "many", nums: []uint{2, 3, 7}, want: 42},
		{name: "with zero", nums: []uint{5, 0}, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := mathx.Mul(test.nums...)

			assert.Equal(t, test.want, got)
		})
	}
}

package aoc_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
)

var (
	//go:embed testdata/day01/smoke.txt
	day01Smoke string
	//go:embed testdata/day01/stars.txt
	day01Stars string
)

func TestDay01Star1(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "smoke", input: day01Smoke, want: 186276},
		{name: "stars", input: day01Stars, want: 399060480},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			day := aoc.NewDay01(test.input)
			got := day.Star1()

			assert.Equal(t, test.want, got)
		})
	}
}

func TestDay01Star2(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "smoke", input: day01Smoke, want: 193050},
		{name: "stars", input: day01Stars, want: 539944710},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			day := aoc.NewDay01(test.input)
			got := day.Star2()

			assert.Equal(t, test.want, got)
		})
	}
}

func TestNewDay01(t *testing.T) {
	t.Parallel()

	require.PanicsWithError(t, `critical: invalid input: strconv.Atoi: parsing "invalid": invalid syntax`, func() {
		aoc.NewDay01("invalid")
	})
}

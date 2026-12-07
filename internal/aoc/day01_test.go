package aoc_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
	"github.com/therenotomorrow/aoc-2026/test/testdata"
)

func TestDay01Star1(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 1}
	tests = tests.WithSmoke(186276).WithStars(399060480)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay01(input)

		return day.Star1()
	})
}

func TestDay01Star2(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 1}
	tests = tests.WithSmoke(193050).WithStars(539944710)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay01(input)

		return day.Star2()
	})
}

func TestNewDay01(t *testing.T) {
	t.Parallel()

	require.PanicsWithError(t, `critical: invalid input: strconv.Atoi: parsing "invalid": invalid syntax`, func() {
		_ = aoc.NewDay01("invalid")
	})
}

package aoc_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
	"github.com/therenotomorrow/aoc-2026/test/testdata"
)

func TestDay03Star1(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 3}
	tests = tests.WithSmoke(2).WithStars(303)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay03(input)

		return day.Star1()
	})
}

func TestDay03Star2(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 3}
	tests = tests.WithSmoke(3).WithStars(1147)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay03(input)

		return day.Star2()
	})
}

func TestNewDay03(t *testing.T) {
	t.Parallel()

	require.NotPanics(t, func() {
		_ = aoc.NewDay03("invalid")
	})
}

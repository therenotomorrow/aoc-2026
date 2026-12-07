package aoc_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
	"github.com/therenotomorrow/aoc-2026/test/testdata"
)

func TestDay02Star1(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 2}
	tests = tests.WithSmoke(16).WithStars(3883)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay02(input)

		return day.Star1()
	})
}

func TestDay02Star2(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 2}
	tests = tests.WithSmoke(25).WithStars(6367)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay02(input)

		return day.Star2()
	})
}

func TestNewDay02(t *testing.T) {
	t.Parallel()

	require.NotPanics(t, func() {
		_ = aoc.NewDay02("invalid")
	})
}

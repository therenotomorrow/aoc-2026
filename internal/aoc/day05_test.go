package aoc_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
	"github.com/therenotomorrow/aoc-2026/test/testdata"
)

func TestDay05Star1(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 5}
	tests = tests.WithSmoke(4268).WithStars(21505)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay05(input)

		return day.Star1()
	})
}

func TestDay05Star2(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 5}
	tests = tests.WithSmoke(35332647).WithStars(39105514)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay05(input)

		return day.Star2()
	})
}

func TestNewDay05(t *testing.T) {
	t.Parallel()

	require.NotPanics(t, func() {
		_ = aoc.NewDay05("invalid")
	})
}

func TestDay05EmptyInput(t *testing.T) {
	t.Parallel()

	day := aoc.NewDay05("")
	got := day.Star2()

	assert.Zero(t, got)
}

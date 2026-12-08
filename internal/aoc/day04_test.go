package aoc_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/therenotomorrow/aoc-2026/internal/aoc"
	"github.com/therenotomorrow/aoc-2026/test/testdata"
)

func TestDay04Star1(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 4}
	tests = tests.WithSmoke(16).WithStars(8122)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay04(input)

		return day.Star1()
	})
}

func TestDay04Star2(t *testing.T) {
	t.Parallel()

	tests := testdata.Tests{Day: 4}
	tests = tests.WithSmoke(29).WithStars(1902)

	tests.Run(t, func(input string) int {
		day := aoc.NewDay04(input)

		return day.Star2()
	})
}

func TestNewDay04(t *testing.T) {
	t.Parallel()

	require.NotPanics(t, func() {
		_ = aoc.NewDay04("invalid")
	})
}

func TestDay04EmptyInput(t *testing.T) {
	t.Parallel()

	day := aoc.NewDay04("")
	got := day.Star2()

	assert.Zero(t, got)
}

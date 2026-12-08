package testdata

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/therenotomorrow/aoc-2026/pkg/errorx"
	"github.com/therenotomorrow/ex"
)

type Tests struct {
	Day   int
	smoke int
	stars int
}

func (t Tests) WithSmoke(smoke int) Tests {
	t.smoke = smoke
	return t
}

func (t Tests) WithStars(stars int) Tests {
	t.stars = stars
	return t
}

type testCase struct {
	name  string
	input string
	want  int
}

type TestFunc func(input string) int

func (t Tests) Run(tt *testing.T, fn TestFunc) {
	tt.Helper()

	for _, test := range t.cases() {
		tt.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := fn(test.input)

			assert.Equal(t, test.want, got)
		})
	}
}

func (t Tests) cases() []testCase {
	tests := []testCase{
		{name: "smoke", input: "", want: t.smoke},
		{name: "stars", input: "", want: t.stars},
	}

	switch t.Day {
	case 1:
		tests[0].input = day01Smoke
		tests[1].input = day01Stars
	case 2:
		tests[0].input = day02Smoke
		tests[1].input = day02Stars
	case 3:
		tests[0].input = day03Smoke
		tests[1].input = day03Stars
	case 4:
		tests[0].input = day04Smoke
		tests[1].input = day04Stars
	case 5:
		tests[0].input = day05Smoke
		tests[1].input = day05Stars
	default:
		ex.Panic(errorx.ErrDayNotDefined)
	}

	return tests
}

var (
	//go:embed day01/smoke.txt
	day01Smoke string
	//go:embed day01/stars.txt
	day01Stars string

	//go:embed day02/smoke.txt
	day02Smoke string
	//go:embed day02/stars.txt
	day02Stars string

	//go:embed day03/smoke.txt
	day03Smoke string
	//go:embed day03/stars.txt
	day03Stars string

	//go:embed day04/smoke.txt
	day04Smoke string
	//go:embed day04/stars.txt
	day04Stars string

	//go:embed day05/smoke.txt
	day05Smoke string
	//go:embed day05/stars.txt
	day05Stars string
)

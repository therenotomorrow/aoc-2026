package mathx

import (
	"strconv"

	"github.com/therenotomorrow/aoc-2026/pkg/errorx"
	"github.com/therenotomorrow/ex"
)

type number interface {
	~int | ~uint
}

func Mul[T number](numbers ...T) T {
	if len(numbers) == 0 {
		return 0
	}

	ret := numbers[0]
	for _, num := range numbers[1:] {
		ret *= num
	}

	return ret
}

func Sum[T number](numbers ...T) T {
	if len(numbers) == 0 {
		return 0
	}

	ret := numbers[0]
	for _, num := range numbers[1:] {
		ret += num
	}

	return ret
}

func MustAtoi(s string) int {
	ret, err := strconv.Atoi(s)
	if err != nil {
		ex.Panic(errorx.ErrInvalidInput.Because(err))
	}

	return ret
}

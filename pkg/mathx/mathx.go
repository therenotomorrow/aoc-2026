package mathx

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

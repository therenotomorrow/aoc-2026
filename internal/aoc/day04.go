package aoc

import (
	"strings"
)

type Day04 struct {
	barcodes []string
}

func NewDay04(input string) Day04 {
	barcodes := strings.Fields(input)

	return Day04{barcodes: barcodes}
}

func (d Day04) Star1() int {
	var cost int

	for _, barcode := range d.barcodes {
		cost += d.shortestInstruction(barcode)
	}

	return cost
}

func (d Day04) Star2() int {
	barcode := strings.Join(d.barcodes, "")

	return d.shortestInstruction(barcode)
}

func (d Day04) shortestInstruction(barcode string) int {
	cost := 0
	zero := rune(0)

	for period := 1; period <= len(barcode); period++ {
		found := true
		instruction := make([]rune, period)

		for idx, code := range barcode {
			switch jdx := idx % period; {
			case code == '?':
				continue

			case instruction[jdx] == zero:
				instruction[jdx] = code

			case instruction[jdx] != code:
				found = false // decided not to break, codes are short
			}
		}

		if found {
			return period
		}
	}

	return cost
}

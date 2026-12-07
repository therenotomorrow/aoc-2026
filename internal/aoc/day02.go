package aoc

import (
	"strings"
)

type Day02 struct {
	program   string
	waypoints []rune
}

func NewDay02(input string) Day02 {
	const waypoints = "roygbv"

	program := strings.TrimSpace(input)

	return Day02{program: program, waypoints: []rune(waypoints)}
}

func (d Day02) Star1() int {
	var curr, dist int

	for _, color := range d.program {
		next := 0

		for i, waypoint := range d.waypoints {
			if waypoint == color {
				next = i

				break
			}
		}

		step := d.step(next, curr)
		dist += step
		curr = next
	}

	return dist
}

func (d Day02) Star2() int {
	var curr, dist int

	count := make(map[rune]int)
	for _, color := range d.program {
		count[color]++
	}

	for range d.program {
		bestNext := -1
		bestDist := 0

		for next, waypoint := range d.waypoints {
			if count[waypoint] == 0 {
				continue
			}

			step := d.step(next, curr)
			if step > bestDist {
				bestNext = next
				bestDist = step
			}
		}

		count[d.waypoints[bestNext]]--
		dist += bestDist
		curr = bestNext
	}

	return dist
}

func (d Day02) step(next, curr int) int {
	size := len(d.waypoints)

	dist := (next - curr + size) % size
	if dist == 0 {
		dist = size
	}

	return dist
}

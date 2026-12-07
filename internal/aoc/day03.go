package aoc

import (
	"fmt"
	"sort"
	"strings"
)

type Day03 struct {
	forest [][]rune
}

func NewDay03(input string) Day03 {
	forest := make([][]rune, 0)
	for line := range strings.FieldsSeq(input) {
		forest = append(forest, []rune(line))
	}

	return Day03{forest: forest}
}

func (d Day03) Star1() int {
	cnt := 0
	rows := len(d.forest)
	cols := len(d.forest[0])

	for y0, line := range d.forest {
		for x0 := range line {
			delta := 1
			x := x0 + delta
			y := y0 + delta

			for y < rows && x < cols {
				point1 := []int{y0, x0}
				point2 := []int{y0, x}
				point3 := []int{y, x0}
				point4 := []int{y, x}

				isTrees := d.isTree(point1) && d.isTree(point2) && d.isTree(point3) && d.isTree(point4)
				if isTrees && d.isSquare(point1, point2, point3, point4) {
					cnt++
				}

				x += delta
				y += delta
			}
		}
	}

	return cnt
}

func (d Day03) Star2() int {
	cnt := 0
	treeArr := make([][]int, 0)
	treeSet := make(map[string]bool)

	for y, line := range d.forest {
		for x := range line {
			point := []int{y, x}

			if key := d.toString(point); d.isTree(point) {
				treeArr = append(treeArr, point)
				treeSet[key] = true
			}
		}
	}

	for i, point1 := range treeArr {
		for _, point2 := range treeArr[i+1:] {
			dx := point2[1] - point1[1]
			dy := point2[0] - point1[0]

			for _, rotation := range [][2]int{{-dy, dx}, {dy, -dx}} {
				point3 := []int{point1[0] + rotation[1], point1[1] + rotation[0]}
				point4 := []int{point2[0] + rotation[1], point2[1] + rotation[0]}

				if key := d.toString(point3); !treeSet[key] {
					continue
				}

				if key := d.toString(point4); treeSet[key] {
					cnt++
				}
			}
		}
	}

	return cnt / 4 //nolint:mnd // Each square is counted four times, once for each side.
}

func (d Day03) toString(p []int) string {
	return fmt.Sprintf("(%d,%d)", p[1], p[0])
}

func (d Day03) isTree(p []int) bool {
	y := p[0]
	x := p[1]

	return d.forest[y][x] == '#'
}

func (d Day03) isSquare(point1, point2, point3, point4 []int) bool {
	const (
		first = iota
		second
		third
		fourth
	)

	points := [][]int{point1, point2, point3, point4}
	distFunc := func(i, j int) int {
		yDiff := points[i][0] - points[j][0]
		xDiff := points[i][1] - points[j][1]

		return xDiff*xDiff + yDiff*yDiff
	}

	dist := []int{
		distFunc(first, second),
		distFunc(first, third),
		distFunc(first, fourth),
		distFunc(second, third),
		distFunc(second, fourth),
		distFunc(third, fourth),
	}

	sort.Ints(dist)

	return dist[0] != dist[5] && dist[0] == dist[3] && dist[4] == dist[5]
}

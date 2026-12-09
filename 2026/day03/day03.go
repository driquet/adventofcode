package day03

import (
	"image"
	"strconv"
	"strings"
)

func Part1(input string) (string, error) {
	return strconv.Itoa(countSquares(input, true)), nil
}

func Part2(input string) (string, error) {
	return strconv.Itoa(countSquares(input, false)), nil
}

// countSquares counts squares whose 4 corners are trees.
func countSquares(input string, axisOnly bool) int {
	trees, isTree := parse(input)

	var count int
	for i, a := range trees {
		for _, b := range trees[i+1:] {
			d := b.Sub(a)
			if axisOnly && d.X != 0 && d.Y != 0 {
				continue
			}
			rot := image.Pt(-d.Y, d.X)
			if isTree[a.Add(rot)] && isTree[b.Add(rot)] {
				count++
			}
		}
	}

	// Each square is found twice.
	return count / 2
}

// parse returns the trees in reading order, plus the same trees as a set.
func parse(input string) ([]image.Point, map[image.Point]bool) {
	var trees []image.Point
	isTree := map[image.Point]bool{}

	for row, line := range strings.Split(strings.TrimSpace(input), "\n") {
		for col, c := range line {
			if c == '#' {
				p := image.Pt(col, row)
				trees = append(trees, p)
				isTree[p] = true
			}
		}
	}

	return trees, isTree
}

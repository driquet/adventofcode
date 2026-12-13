package day06

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
)

func parseInput(input string) map[int][]int {
	links := make(map[int][]int)

	for _, line := range strings.Fields(input) {
		fromStr, after, _ := strings.Cut(line, "-")
		from, _ := strconv.Atoi(fromStr)

		for _, toStr := range strings.Split(after, ",") {
			to, _ := strconv.Atoi(toStr)
			links[from] = append(links[from], to)
			links[to] = append(links[to], from)
		}

	}

	return links
}

func Part1(input string) (string, error) {
	links := parseInput(input)

	// Locate corners
	seen := make(map[int]bool)
	var queue []int
	for node, neighbors := range links {
		if len(neighbors) == 2 {
			queue = append(queue, node)
			seen[node] = true
		}
	}

	for len(queue) > 1 {
		var nextQueue []int
		for _, node := range queue {
			for _, neighbor := range links[node] {
				if !seen[neighbor] {
					nextQueue = append(nextQueue, neighbor)
					seen[neighbor] = true
				}
			}
		}
		queue = nextQueue
	}

	return strconv.Itoa(queue[0]), nil
}

func Part2(input string) (string, error) {
	links := parseInput(input)

	// Determine square size
	count := len(links)
	size := int(math.Sqrt(float64(count)))

	// Build grid
	grid := make([][]int, size)
	for row := range size {
		grid[row] = make([]int, size)
	}

	placed := make(map[int]bool)
	reversed := make(map[int]image.Point)
	neighborsLeft := func(target int) []int {
		var nodes []int
		for _, node := range links[target] {
			if !placed[node] {
				nodes = append(nodes, node)
			}
		}
		return nodes
	}

	// Locate one corner
	var corner int
	for node, neighbors := range links {
		if len(neighbors) == 2 {
			corner = node
			break
		}
	}

	// Place corner
	grid[0][0] = corner
	placed[corner] = true
	reversed[corner] = image.Pt(0, 0)

	// Row 0
	prev := corner
	current := links[corner][0]
	for col := 1; col < size; col++ {
		grid[0][col] = current
		placed[current] = true
		reversed[current] = image.Pt(col, 0)

		if col == size-1 {
			break
		}

		for _, neighbor := range links[current] {
			if neighbor != prev && len(links[neighbor]) < 4 {
				prev, current = current, neighbor
				break
			}
		}
	}

	// Other rows
	for row := 1; row < size; row++ {
		for col := range size {
			above := grid[row-1][col]
			left := neighborsLeft(above)

			current := left[0]
			grid[row][col] = current
			placed[current] = true
			reversed[current] = image.Pt(col, row)
		}
	}

	// Targets
	// target1 := image.Pt(11, 20)
	// target2 := image.Pt(10, 22)
	// target3 := image.Pt(12, 20)
	target1 := image.Pt(47, 30)
	target2 := image.Pt(29, 59)
	target3 := image.Pt(56, 35)

	// Compute relative vectors
	v2 := reversed[2].Sub(reversed[1])
	v3 := reversed[3].Sub(reversed[1])
	w2 := target2.Sub(target1)
	w3 := target3.Sub(target1)

	// Transforming the coordinates
	transform := func(p image.Point, swap, negX, negY bool) image.Point {
		if swap {
			p.X, p.Y = p.Y, p.X
		}
		if negX {
			p.X = -p.X
		}
		if negY {
			p.Y = -p.Y
		}
		return p
	}

	// Find the matching geometry
	var chosen [3]bool
	for _, swap := range []bool{true, false} {
		for _, negX := range []bool{true, false} {
			for _, negY := range []bool{true, false} {
				if transform(v2, swap, negX, negY) == w2 &&
					transform(v3, swap, negX, negY) == w3 {
					chosen[0] = swap
					chosen[1] = negX
					chosen[2] = negY
				}
			}
		}
	}

	// wanted := 7
	wanted := 2026
	v := reversed[wanted].Sub(reversed[1])
	answer := target1.Add(transform(v, chosen[0], chosen[1], chosen[2]))

	return fmt.Sprintf("%d,%d", answer.X, answer.Y), nil
}

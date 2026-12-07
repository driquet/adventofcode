package day02

import (
	"fmt"
	"strconv"
	"strings"
)

const seq = "roygbv"

func Part1(input string) (string, error) {
	program, err := parse(input)
	if err != nil {
		return "", err
	}

	const n = len(seq)
	var pos, total int
	for _, target := range program {
		next := strings.IndexRune(seq, target)
		total += (next-pos+n-1)%n + 1 // always moves: same colour = full lap
		pos = next
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	program, err := parse(input)
	if err != nil {
		return "", err
	}

	// Count per letter
	counts := make(map[rune]int)
	for _, target := range program {
		counts[target]++
	}

	var total, loss int
	for idx, target := range "rvbgyo" {
		if count := counts[target]; count > 0 {
			total += 6 * count
			loss = idx // steps back from r to the last letter present
		}
	}

	return strconv.Itoa(total - loss), nil
}

// parse trims the input and rejects unknown colours.
func parse(input string) (string, error) {
	program := strings.TrimSpace(input)
	for _, c := range program {
		if !strings.ContainsRune(seq, c) {
			return "", fmt.Errorf("unknown colour %q", c)
		}
	}
	return program, nil
}

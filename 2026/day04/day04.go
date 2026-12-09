package day04

import (
	"strconv"
	"strings"
)

func hasPeriodPattern(line string, size int) bool {
	pattern := []byte(line[:size])

	for i := size; i < len(line); i++ {
		p, c := pattern[i%size], line[i]

		switch {
		case p == '?':
			// Fill the wildcard in the pattern
			pattern[i%size] = c
		case c != '?' && c != p:
			return false
		}
	}

	return true
}

func Part1(input string) (string, error) {
	var total int
	for _, line := range strings.Fields(input) {
		for size := 1; size <= len(line); size++ {
			if hasPeriodPattern(line, size) {
				total += size
				break
			}
		}
	}

	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	s := strings.Join(strings.Fields(input), "")

	for size := 1; size <= len(s); size++ {
		if hasPeriodPattern(s, size) {
			return strconv.Itoa(size), nil
		}
	}

	return "0", nil
}

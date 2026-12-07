package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Part1 multiplies the three most frequent ids.
func Part1(input string) (string, error) {
	ids, err := rankedIDs(input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(ids[0] * ids[1] * ids[2]), nil
}

// Part2 multiplies the three least frequent ids.
func Part2(input string) (string, error) {
	ids, err := rankedIDs(input)
	if err != nil {
		return "", err
	}
	n := len(ids)
	return strconv.Itoa(ids[n-1] * ids[n-2] * ids[n-3]), nil
}

// rankedIDs returns the distinct ids, most frequent first (ties: smallest
// first). It returns an error if there are fewer than three.
func rankedIDs(input string) ([]int, error) {
	counts := map[int]int{}
	for _, field := range strings.Fields(input) {
		id, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("bad id %q: %w", field, err)
		}
		counts[id]++
	}
	if len(counts) < 3 {
		return nil, fmt.Errorf("need at least 3 distinct ids, got %d", len(counts))
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	return ids, nil
}

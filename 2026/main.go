package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/driquet/adventofcode/2026/day01"
	"github.com/driquet/adventofcode/2026/day02"
	"github.com/driquet/adventofcode/2026/day03"
	"github.com/driquet/adventofcode/2026/day04"
	"github.com/driquet/adventofcode/2026/day05"
	"github.com/driquet/adventofcode/2026/day06"
)

type part func(input string) (string, error)

// days[i] holds both parts of day i+1.
var days = [][2]part{
	{day01.Part1, day01.Part2},
	{day02.Part1, day02.Part2},
	{day03.Part1, day03.Part2},
	{day04.Part1, day04.Part2},
	{day05.Part1, day05.Part2},
	{day06.Part1, day06.Part2},
}

// Budget: 24 parts in 500ms, so about 20ms per part.
const (
	partGreen   = 20 * time.Millisecond
	partYellow  = 50 * time.Millisecond
	totalGreen  = 400 * time.Millisecond
	totalYellow = 500 * time.Millisecond
)

func main() {
	log.SetFlags(0)
	day := flag.Int("day", 0, "day to run (0 = all days)")
	input := flag.String("input", "", "input file, requires -day (default dayNN/input.txt)")
	flag.Parse()

	if *day < 0 || *day > len(days) {
		log.Fatalf("no day %d: have 1 to %d", *day, len(days))
	}
	if *input != "" && *day == 0 {
		log.Fatal("-input requires -day")
	}

	first, last := 1, len(days)
	if *day != 0 {
		first, last = *day, *day
	}

	var total time.Duration
	ok := true
	for d := first; d <= last; d++ {
		path := *input
		if path == "" {
			path = fmt.Sprintf("day%02d/input.txt", d)
		}
		elapsed, dayOK := runDay(d, path)
		total += elapsed
		ok = ok && dayOK
	}
	fmt.Printf("%-39s %s\n", "total", colorize(total, totalGreen, totalYellow))

	if !ok {
		os.Exit(1)
	}
}

// runDay runs and prints both parts, returning the time spent in them and
// whether both succeeded.
func runDay(day int, path string) (time.Duration, bool) {
	label := fmt.Sprintf("day %02d", day)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("%s  error: %v\n", label, err)
		return 0, false
	}

	var total time.Duration
	ok := true
	for i, run := range days[day-1] {
		start := time.Now()
		answer, err := run(string(data))
		elapsed := time.Since(start)
		total += elapsed
		if err != nil {
			answer = "error: " + err.Error()
			ok = false
		}
		fmt.Printf("%-6s  part %d  %-23s %s\n", label, i+1, answer, colorize(elapsed, partGreen, partYellow))
		label = ""
	}
	return total, ok
}

// colorize formats d in green up to green, yellow up to yellow, red above.
func colorize(d, green, yellow time.Duration) string {
	color := 31 // red
	switch {
	case d <= green:
		color = 32
	case d <= yellow:
		color = 33
	}
	return fmt.Sprintf("\x1b[%dm%10s\x1b[0m", color, d.Round(time.Microsecond))
}

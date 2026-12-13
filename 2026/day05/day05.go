package day05

import (
	"fmt"
	"strconv"
	"strings"
)

type opType int

const (
	opVal opType = iota + 1
	opMul
	opDiv
	opReplace
	opOct
	opBksp
)

type button struct {
	op       opType
	val      int
	from, to string
}

func (b button) apply(value int) int {
	switch b.op {
	case opVal:
		return value*10 + b.val
	case opMul:
		return value * b.val
	case opDiv:
		return value / b.val
	case opReplace:
		res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), b.from, b.to))
		return res
	case opOct:
		res, _ := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return res
	case opBksp:
		return value / 10
	}
	return value
}

func parseInput(input string) ([]button, error) {
	var buttons []button
	var err error

	atoi := func(s string) int {
		n, e := strconv.Atoi(s)
		if e != nil && err == nil {
			err = fmt.Errorf("bad number in button: %q", s)
		}
		return n
	}

	for _, tok := range strings.Fields(input) {
		tok = strings.Trim(tok, "[]")
		var b button
		if tok == "bksp" {
			b.op = opBksp
		} else if tok == "oct" {
			b.op = opOct
		} else if from, to, ok := strings.Cut(tok, "->"); ok {
			atoi(from)
			atoi(to)
			b.op, b.from, b.to = opReplace, from, to
		} else if rest, ok := strings.CutPrefix(tok, "*"); ok {
			b.op, b.val = opMul, atoi(rest)
		} else if rest, ok := strings.CutPrefix(tok, "/"); ok {
			b.op, b.val = opDiv, atoi(rest)
		} else {
			b.op, b.val = opVal, atoi(tok)
		}
		buttons = append(buttons, b)
	}

	return buttons, err
}

func Part1(input string) (string, error) {
	buttons, err := parseInput(input)
	if err != nil {
		return "", err
	}

	seen := make(map[int]bool)
	var sum int

	for _, a := range buttons {
		if a.op != opVal && a.op != opReplace {
			continue
		}

		for _, b := range buttons {
			for _, c := range buttons {
				val := a.apply(0)
				val = b.apply(val)
				val = c.apply(val)

				if !seen[val] {
					seen[val] = true
					sum += val
				}
			}
		}
	}

	return strconv.Itoa(sum), nil
}

func Part2(input string) (string, error) {
	buttons, err := parseInput(input)
	if err != nil {
		return "", err
	}

	seen := map[int]bool{0: true}
	stack := []int{0}
	var sum int

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, b := range buttons {
			res := b.apply(current)
			if res > 9999 || seen[res] {
				continue
			}

			seen[res] = true
			sum += res
			stack = append(stack, res)
		}
	}

	return strconv.Itoa(sum), nil
}

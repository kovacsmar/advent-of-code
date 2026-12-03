// Package part2 contains part2 solution
package part2

import (
	"iter"
	"strings"
)

var (
	RED    = 0
	ORANGE = 1
	YELLOW = 2
	GREEN  = 3
	BLUE   = 4
	VIOLET = 5
)

func Solve(lines iter.Seq[string]) int {
	programs := make([]string, 0, 1)
	for v := range lines {
		programs = append(programs, v)
	}
	if len(programs) > 1 {
		return -1
	}
	program := programs[0]

	indicatedColors := strings.SplitSeq(program, "")

	counter := make(map[int]int, 0)

	for ind := range indicatedColors {
		var next int
		switch ind {
		case "r":
			next = RED
		case "o":
			next = ORANGE
		case "y":
			next = YELLOW
		case "g":
			next = GREEN
		case "b":
			next = BLUE
		case "v":
			next = VIOLET
		}
		counter[next]++
	}

	sum := 0

	last := RED

	sequence := []int{RED, VIOLET, BLUE, GREEN, YELLOW, ORANGE}
	seqLen := len(sequence)

	for _, v := range sequence {
		c := counter[v]
		if c > 0 {
			sum += (c - 1) * seqLen
			if v > last {
				sum += v - last
			} else {
				sum += seqLen - (last - v)
			}
			last = v
		}
	}

	return sum
}

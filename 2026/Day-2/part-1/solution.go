// Package part1 contains part1 solution
package part1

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

	sum := 0
	currentPosition := 0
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
		if currentPosition < next {
			sum += next - currentPosition
		} else {
			sum += 6 - (currentPosition - next)
		}
		currentPosition = next
	}

	return sum
}

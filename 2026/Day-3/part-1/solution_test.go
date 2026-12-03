package part1_test

import (
	"strings"
	"testing"

	part1 "day-3/part-1"
)

var testCases = []string{
	`#...#
.....
.....
.....
#...#`,
	`.#..#
.....
.....
.#..#
.....`,

	`.....
.....
.##..
.##..
.....`,
	`#.###
.##.#
##.##
.#.#.
.##.#`,
	`#..#
.##.
.##.
#..#`,
	`#...#
.....
..#.#
.....
#.#.#`,
	`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
	`.##..
.##.#
.....
#.##.
..##.`,
	`#.#.#
.....
#.#.#
.....
#.#.#`,
	`#####
#####
#####
#####
#####`,
}

var solutions = []int{
	1,
	1,
	1,
	1,
	2,
	2,
	2,
	2,
	5,
	30,
}

func TestPart1(t *testing.T) {
	if len(testCases) != len(solutions) {
		t.Fatal("Test cases and expected values are not the same length")
	}
	for i := range testCases {
		got := part1.Solve(strings.FieldsSeq(testCases[i]))
		expected := solutions[i]
		if got != expected {
			t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
		}
	}
}

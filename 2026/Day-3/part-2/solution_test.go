package part2_test

import (
	"strings"
	"testing"

	part2 "day-3/part-2"
)

func TestPart2(t *testing.T) {
	testCases := []struct {
		desc     string
		example  string
		expected int
	}{
		{
			desc:     "maps each contain one square/1",
			example:  "#...#\n" + ".....\n" + ".....\n" + ".....\n" + " #...#",
			expected: 1,
		},
		{
			desc:     "maps each contain one square/2",
			example:  ".#...\n" + "....#\n" + ".....\n" + "#....\n" + "...#.",
			expected: 1,
		},
		{
			desc:     "maps each contain one square/3",
			example:  "..#..\n" + ".....\n" + "#...#\n" + ".....\n" + "..#..",
			expected: 1,
		},
		{
			desc:     "maps each contain one square/4",
			example:  "....#..\n" + ".......\n" + "#......\n" + ".......\n" + "......#\n" + ".......\n" + "..#....\n",
			expected: 1,
		},
		{
			desc:     "maps each contain one square/5",
			example:  "...#..\n" + "......\n" + "#.....\n" + " .....#\n" + "......\n" + "..#...",
			expected: 1,
		},
		{
			desc:     "maps each contain six square/1",
			example:  "#..#..#\n" + ".......\n" + ".......\n" + "#..#..#\n" + ".......\n" + ".......\n" + "#..#..#\n",
			expected: 6,
		},
		{
			desc:     "maps each contain six square/2",
			example:  "..#....\n" + "....#..\n" + ".#....#\n" + "...#...\n" + "#....#.\n" + "..#....\n" + "....#..\n",
			expected: 6,
		},
		{
			desc:     "map contains five squares",
			example:  "#.###\n" + ".##.#\n" + "##.##\n" + ".#.#.\n" + ".##.#\n",
			expected: 5,
		},
		{
			desc:     "map contains 196 squares",
			example:  "#######\n" + "#######\n" + "#######\n" + "#######\n" + "#######\n" + "#######\n" + "#######",
			expected: 196,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			got := part2.Solve(strings.FieldsSeq(tC.example))
			if got != tC.expected {
				t.Errorf("Test failed with expected value: %v, test output: %v", tC.expected, got)
			} else {
				t.Logf("Succeed with: %v", got)
			}
		})
	}
}

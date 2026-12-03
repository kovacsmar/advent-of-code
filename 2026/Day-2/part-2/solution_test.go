package part2_test

import (
	"strings"
	"testing"

	part2 "day-2/part-2"
)

func TestPart2(t *testing.T) {
	otherCases := []struct {
		expected int
		input    string
	}{
		{32, "rybryb"},
		{33, "vrvbvg"},
		{55, "groovyyoyo"},
		{103, "roygbvroygbvroygbv"},
	}
	for _, o := range otherCases {
		got := part2.Solve(strings.SplitSeq(o.input, "\n"))
		if got != o.expected {
			t.Errorf("Test failed with expected value: %v, test output: %v", o.expected, got)
		}
	}
}

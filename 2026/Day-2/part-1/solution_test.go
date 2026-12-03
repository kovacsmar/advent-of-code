package part1_test

import (
	"strings"
	"testing"

	"day-2/reader"

	part1 "day-2/part-1"
)

func TestPart1(t *testing.T) {
	expected := 16
	got := part1.Solve(reader.ReadInput("../input/test.txt"))
	if got != expected {
		t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
	}

	otherCases := []struct {
		expected int
		input    string
	}{
		{11, "roygbv"},
		{30, "vbgyor"},
		{35, "vvvvvv"},
	}
	for _, o := range otherCases {
		got = part1.Solve(strings.SplitSeq(o.input, "\n"))
		if got != o.expected {
			t.Errorf("Test failed with expected value: %v, test output: %v", o.expected, got)
		}
	}
}

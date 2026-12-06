package part2_test

import (
	"testing"

	"day-4/reader"

	part2 "day-4/part-2"
)

func TestPart2(t *testing.T) {
	expected := 16
	got := part2.Solve(reader.ReadInput("../input/test2.txt"))
	if got != expected {
		t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
	}
}

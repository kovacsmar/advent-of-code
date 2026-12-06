package part2_test

import (
	"testing"

	"day-5/reader"

	part2 "day-5/part-2"
)

func TestPart2(t *testing.T) {
	expected := 35332647
	got := part2.Solve(reader.ReadInput("../input/test.txt"))
	if got != expected {
		t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
	}
}

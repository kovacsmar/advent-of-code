package part1_test

import (
	"testing"

	"day-5/reader"

	part1 "day-5/part-1"
)

func TestPart1(t *testing.T) {
	expected := 4268
	got := part1.Solve(reader.ReadInput("../input/test.txt"))
	if got != expected {
		t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
	}
}

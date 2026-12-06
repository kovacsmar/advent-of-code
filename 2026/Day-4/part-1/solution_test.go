package part1_test

import (
	"testing"

	"day-4/reader"

	part1 "day-4/part-1"
)

func TestPart1(t *testing.T) {
	expected := 16
	got := part1.Solve(reader.ReadInput("../input/test.txt"))
	if got != expected {
		t.Errorf("Test failed with expected value: %v, test output: %v", expected, got)
	}
}

func TestInstructions(t *testing.T) {
	// barcode: rgbrgbrgbr
	// sequence: rgb
	// barcode: ?rv
	// sequence: vr
	// barcode: o??v???y
	// sequence: ooyvv
	// barcode: ??bg?v??
	// sequence: bvbg
	// barcode: ??b?????
	// sequence: b
	// barcode: ???
	// sequence: o
	testCases := []struct {
		desc    string
		barcode string
		want    int
	}{
		{
			desc:    "rgbrgbrgbr",
			barcode: "rgbrgbrgbr",
			want:    3,
		},
		{
			desc:    "?rv",
			barcode: "?rv",
			want:    2,
		},
		{
			desc:    "o??v???y",
			barcode: "o??v???y",
			want:    5,
		},
		{
			desc:    "??bg?v??",
			barcode: "??bg?v??",
			want:    4,
		},
		{
			desc:    "??b?????",
			barcode: "??b?????",
			want:    1,
		},
		{
			desc:    "???",
			barcode: "???",
			want:    1,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			got := part1.Instruction(tC.barcode)
			if got != tC.want {
				t.Errorf("Wanted: %d, got: %d", tC.want, got)
			}
		})
	}
}

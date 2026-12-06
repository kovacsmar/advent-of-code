// Package part1 contains part1 solution
package part1

import (
	"iter"
	"strings"
)

func Solve(lines iter.Seq[string]) int {
	barcodes := make([]string, 0)
	for line := range lines {
		barcodes = append(barcodes, line)
	}

	sum := 0
	for _, barcode := range barcodes {
		sum += Instruction(barcode)
	}

	return sum
}

const WILDCARD rune = '?'

func Instruction(barcode string) int {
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

	for i := range len(barcode) {
		if check(barcode[:i], barcode) {
			return i
		}
	}
	return len(barcode)
}

func check(instruction, barcode string) bool {
	if len(instruction) > len(barcode) || len(instruction) == 0 {
		return false
	}
	var b strings.Builder
	multiplicator := (len(barcode) / len(instruction)) + 1
	for range multiplicator {
		b.WriteString(instruction)
	}

	pattern := []rune(b.String())
	barcodeR := []rune(barcode)

	for i := range pattern[:len(barcodeR)] {
		if pattern[i] != WILDCARD && pattern[i] != barcodeR[i] && barcodeR[i] != WILDCARD {
			return false
		}
		if pattern[i] == WILDCARD && barcodeR[i] != WILDCARD {
			n := i % len(instruction)
			for n < len(pattern) {
				pattern[n] = barcodeR[i]
				n += len(instruction)
			}
		}
	}

	return true
}

// Package part2 contains part2 solution
package part2

import (
	"fmt"
	"iter"
	"strings"
)

const WILDCARD rune = '?'

func Solve(lines iter.Seq[string]) int {
	var build strings.Builder

	fmt.Println("Solve started")

	for line := range lines {
		build.WriteString(line)
	}

	barcode := build.String()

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

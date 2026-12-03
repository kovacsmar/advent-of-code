// Package part1 contains part1 solution
package part1

import (
	"iter"
	"strings"
)

func Solve(lines iter.Seq[string]) int {
	matrix := make([][]bool, 0)
	for l := range lines {
		row := make([]bool, 0)
		for item := range strings.SplitSeq(l, "") {
			if item == "#" {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}
		matrix = append(matrix, row)
	}

	count := 0

	for i := range matrix {
		for j := range matrix[i] {
			if matrix[i][j] {
				k, l := i+1, j+1
				for k < len(matrix) && l < len(matrix[k]) {
					if matrix[k][l] && matrix[i][l] && matrix[k][j] {
						count++
					}
					k++
					l++
				}
			}
		}
	}

	return count
}

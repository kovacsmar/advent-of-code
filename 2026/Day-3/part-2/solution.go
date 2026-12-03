// Package part2 contains part2 solution
package part2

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
				k := i
				for k < len(matrix) {
					l := j + 1
					for l < len(matrix) {
						kk := k - i
						ll := l - j
						if matrix[k][l] && // checked
							i+ll < len(matrix) &&
							j-kk >= 0 &&
							matrix[i+ll][j-kk] && // checked
							k+ll < len(matrix) &&
							l-kk >= 0 &&
							matrix[k+ll][l-kk] { // checked
							count++
						}
						l++
					}
					k++
				}
			}
		}
	}
	return count
}

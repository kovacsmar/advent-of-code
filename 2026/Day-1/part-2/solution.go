// Package part2 contains part2 solution
package part2

import (
	"iter"

	"day-1/counts"
)

func Solve(lines iter.Seq[string]) int {
	uniqueCounts := counts.UniqueSort(lines)

	return uniqueCounts[0] * uniqueCounts[1] * uniqueCounts[2]
}

// Package part1 contains part1 solution
package part1

import (
	"iter"

	"day-1/counts"
)

func Solve(lines iter.Seq[string]) int {
	uniqueCounts := counts.UniqueSort(lines)

	return uniqueCounts[len(uniqueCounts)-3] * uniqueCounts[len(uniqueCounts)-2] * uniqueCounts[len(uniqueCounts)-1]
}

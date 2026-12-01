// Package counts to sort unique counts of the containerIDs
package counts

import (
	"iter"
	"slices"
	"strconv"
)

func UniqueSort(lines iter.Seq[string]) []int {
	containerIDs := make(map[int]int, 0)
	for line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		containerIDs[id]++
	}

	uniqueCounts := make([]int, 0, len(containerIDs))

	for k := range containerIDs {
		uniqueCounts = append(uniqueCounts, k)
	}

	slices.SortFunc(uniqueCounts, func(a int, b int) int {
		return containerIDs[a] - containerIDs[b]
	})

	return uniqueCounts
}

package main

import (
	"fmt"
	"iter"
)

func queryForCorner(sparseMap map[int][]int, row int, col int) bool {
	if row < 0 || col < 0 {
		return false
	}
	if sparseMap[row] == nil {
		return false
	}
	for _, maybeCol := range sparseMap[row] {
		if maybeCol == col {
			return true
		}
		if maybeCol > col {
			return false
		}
	}
	return false
}

func getAllRotatedUpperRightCorners(sparseMap map[int][]int, ulRow int, ulCol int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for row, colSlice := range sparseMap {
			if row < ulRow {
				continue
			}
			for _, col := range colSlice {
				if col <= ulCol {
					continue
				}
				if !yield(row, col) {
					return
				}
			}
		}
	}
}

func two(input string) {
	// we'll always assume that a # is the upper left corner of a square and prove ourselves correct or incorrect
	sparseMap, _, _ := MakeSparseMap(input)

	squareCount := 0
	for ulRow, colSlice := range sparseMap {
		for _, ulCol := range colSlice {
			for urRow, urCol := range getAllRotatedUpperRightCorners(sparseMap, ulRow, ulCol) {
				rise := urRow - ulRow
				run := urCol - ulCol
				// ur -> br is urRow + run, urCol - rise
				// ul -> bl is ulRow + run, ulCol - rise
				if queryForCorner(sparseMap, urRow+run, urCol-rise) && queryForCorner(sparseMap, ulRow+run, ulCol-rise) {
					squareCount += 1
				}
			}
		}
	}
	fmt.Printf("%d squares found\n", squareCount)
}

package main

import "fmt"

func MakeSparseMap(input string) (map[int][]int, int, int) {
	sparseMap := make(map[int][]int)

	line := 0
	col := 0
	maxCol := -1
	for _, char := range input {
		if char == rune('\n') {
			line += 1
			if maxCol == -1 {
				maxCol = col
			}
			col = 0
			continue
		}
		if char == rune('#') {
			sparseMap[line] = append(sparseMap[line], col)
		}
		col += 1
	}
	maxLine := line + 1
	return sparseMap, maxCol, maxLine
}

func one(input string) {
	// we'll always assume that a # is the upper left corner of a square and prove ourselves correct or incorrect
	sparseMap, _, height := MakeSparseMap(input)

	squareCount := 0
	for topLine, colSlice := range sparseMap {
		for colIdx, leftUpper := range colSlice {
			for _, rightUpper := range colSlice[colIdx+1:] {
				spacing := rightUpper - leftUpper
				bottomLine := topLine + spacing
				if bottomLine >= height || sparseMap[bottomLine] == nil {
					// fmt.Printf(
					// 	"(%d, %d) and (%d, %d) cannot form the top of a square as there are no corners present at line %d\n",
					// 	leftUpper,
					// 	topLine,
					// 	rightUpper,
					// 	topLine,
					// 	bottomLine,
					// )
					continue
				}
				leftFound := false
				rightFound := false
				for _, lowerMaybe := range sparseMap[bottomLine] {
					if lowerMaybe == leftUpper {
						leftFound = true
						continue
					}
					if !leftFound && lowerMaybe > leftUpper {
						// fmt.Printf(
						// 	"(%d, %d) and (%d, %d) cannot form the top of a square as there is no lower left corner present at (%d, %d)\n",
						// 	leftUpper,
						// 	topLine,
						// 	rightUpper,
						// 	topLine,
						// 	leftUpper,
						// 	bottomLine,
						// )
						break
					}
					if lowerMaybe == rightUpper {
						rightFound = true
						break
					}
					if lowerMaybe > rightUpper {
						break
					}
				}
				if rightFound {
					squareCount += 1
				}
			}
		}
	}
	fmt.Printf("%d squares found\n", squareCount)
}

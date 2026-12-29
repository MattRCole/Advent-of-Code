package main

import "fmt"

var traversal = "roygbv"

func one(input string) {
	index := 0
	length := len(traversal)
	charToIndex := make(map[byte]int)
	for charIdx := range traversal {
		char := traversal[charIdx]
		fmt.Printf("Making index for char %c to index %d\n", char, index)
		charToIndex[char] = index
		index += 1
	}

	index = 0
	travelTotal := 0
	for charIndex := range input {
		char := input[charIndex]
		if char == byte(10) {
			fmt.Println("Skipping linefeed")
			break
		}
		charTraversalIndex := charToIndex[char]
		toTravel := 0
		if charTraversalIndex <= index {
			toTravel = length + charTraversalIndex - index
		} else {
			toTravel = charTraversalIndex - index
		}
		fmt.Printf("Traveling a total of %d steps from %c to %d\n", toTravel, traversal[index], char)
		travelTotal += toTravel
		index = charTraversalIndex
	}
	fmt.Printf("Traveled a total of %d steps", travelTotal)
}

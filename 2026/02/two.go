package main

import "fmt"

func two(input string) {
	index := 0
	length := len(traversal)
	charToIndex := make(map[byte]int)
	for charIdx := range traversal {
		char := traversal[charIdx]
		fmt.Printf("Making index for char %c to index %d\n", char, index)
		charToIndex[char] = index
		index += 1
	}

	charCounts := make(map[byte]int)
	for charIndex := range input {
		char := input[charIndex]
		if char == byte(10) {
			fmt.Println("Skipping linefeed")
			break
		}
		charCounts[char] += 1
	}
	index = 0
	for i := 0; i < length; i += 1 {
		char := traversal[i]
		fmt.Printf("We have %d instances of %c\n", charCounts[char], char)
	}
	travelTotal := 0
	index = 0
	for i := length - 1; i >= 0; i -= 1 {
		char := traversal[(i+1)%length]
		if charCounts[char] == 0 {
			// we don't travel at all
			// nor would we update our current index
			continue
		}
		charTraversalIndex := charToIndex[char]
		initialTravel := 0
		if charTraversalIndex <= index {
			initialTravel = length + charTraversalIndex - index
		} else {
			initialTravel = charTraversalIndex - index
		}
		// so we take initialTravel + (charCounts - 1) * length
		travel := initialTravel + ((charCounts[char] - 1) * length)
		// fmt.Printf("Traveling a total of %d steps from %c to %c then looping %d times for a total of %d steps traveled\n", initialTravel, traversal[index], char, charCounts[char]-1, travel)
		travelTotal += travel
		index = charTraversalIndex
	}
	fmt.Printf("Traveled a total of %d steps", travelTotal)
}

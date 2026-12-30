package main

import (
	"fmt"
	"github.com/mattrcole/advent-of-code/2026/util"
	"os"
	"strconv"
)

var day = 3
var example = "#######\n#######\n#######\n#######\n#######\n#######\n#######"

func main() {
	part, err := strconv.Atoi(os.Args[1])
	useExample := len(os.Args) > 2
	if err != nil || part < 0 || part > 2 {
		fmt.Fprintf(os.Stderr, "Could not parse day, expected 1 or 2, got %s, error: %v", os.Args[1], err)
		os.Exit(1)
	}
	var input = example
	if useExample == false {
		input, err = util.ReadInput(day)

		if err != nil {
			fmt.Fprintf(os.Stderr, "Could not read input for day %d. Error: %v", day, err)
			os.Exit(1)
		}
	}

	if part == 1 {
		one(input)
	}

	if part == 2 {
		two(input)
	}
}

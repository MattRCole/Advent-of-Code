package main

import (
	"fmt"
	"github.com/mattrcole/advent-of-code/2026/util"
	"os"
	"strconv"
)

var day = 4

var example = "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"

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

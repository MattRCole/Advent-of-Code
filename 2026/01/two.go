package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func two(input string) {
	i := 0
	num_map := make(map[int]int)
	for line := range strings.Lines(input) {
		var toParse = line

		if line[len(line)-1] == '\n' {
			toParse = line[:len(line)-1]
		}

		number, err := strconv.Atoi(toParse)
		num_map[number] = num_map[number] + 1

		if err != nil {
			fmt.Fprintf(os.Stderr, "Could not parse int from line #%d. Line: '%s'\n", i+1, toParse)
			return
		}
		i += 1
	}
	first_num := -1
	first_count := 0
	second_num := -1
	second_count := 0
	third_num := -1
	third_count := 0
	for num, count := range num_map {
		if count < first_count || first_num == -1 {
			third_num = second_num
			third_count = second_count
			second_num = first_num
			second_count = first_count
			first_num = num
			first_count = count
		} else if count < second_count || second_num == -1 {
			third_num = second_num
			third_count = second_count
			second_num = num
			second_count = count
		} else if count < third_count || third_num == -1 {
			third_num = num
			third_count = count
		}
	}

	fmt.Printf("%d (%d) * %d (%d) * %d (%d) = %d", first_num, first_count, second_num, second_count, third_num, third_count, first_num*second_num*third_num)
}

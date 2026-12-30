package main

import (
	"fmt"
	"os"
)

func PopNextKey(numMap map[int]bool) (int, map[int]bool) {
	for key, _ := range numMap {
		delete(numMap, key)
		return key, numMap
	}
	return 0, make(map[int]bool)
}

func two(input string) {
	buttons, err := ParseButtons(input)
	if err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		return
	}
	toProcess := map[int]bool{0: true}
	processed := map[int]bool{}
	var curr int
	for len(toProcess) > 0 {
		curr, toProcess = PopNextKey(toProcess)
		for _, buttonFn := range buttons {
			res := buttonFn(curr)
			if res > 9999 || processed[res] == true || curr == res {
				continue
			}
			toProcess[res] = true
		}
		processed[curr] = true
	}
	total := 0
	for reachedNum, _ := range processed {
		total += reachedNum
	}
	fmt.Printf("Sum of all reachable numbers given instruction set: %d\n", total)
}

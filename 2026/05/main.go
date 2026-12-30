package main

import (
	"github.com/mattrcole/advent-of-code/2026/util"
)

var day = 5

var example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func main() {
	util.Launch(one, two, example, day)
}

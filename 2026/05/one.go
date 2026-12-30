package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func Append(curr int, toAppend string) int {
	res, _ := strconv.ParseInt(strconv.FormatInt(int64(curr), 10)+toAppend, 10, 32)
	return int(res)
}

func Mult(curr int, toMult string) int {
	toMultI, _ := strconv.ParseInt(toMult, 10, 32)
	return curr * int(toMultI)
}

func Div(curr int, toDiv string) int {
	toDivI, _ := strconv.ParseInt(toDiv, 10, 32)
	return curr / int(toDivI)
}

func Backspace(curr int) int {
	currS := strconv.FormatInt(int64(curr), 10)
	res, _ := strconv.ParseInt(currS[:len(currS)-1], 10, 32)
	return int(res)
}

func Replace(curr int, toReplace string, replaceWith string) int {
	toReplaceR := rune(toReplace[0])
	replaceWithR := rune(replaceWith[0])
	currS := strconv.FormatInt(int64(curr), 10)
	result := ""
	for _, cRune := range currS {
		if cRune == toReplaceR {
			result += string(replaceWithR)
		} else {
			result += string(cRune)
		}
	}
	res, _ := strconv.ParseInt(result, 10, 32)
	return int(res)
}

func Oct(curr int) int {
	res, _ := strconv.ParseInt(strconv.FormatInt(int64(curr), 8), 10, 32)
	return int(res)
}

func nextRune(button string) (rune, string) {
	cRune, size := utf8.DecodeRuneInString(button)
	return cRune, button[size:]
}

func isNumber(r rune) bool {
	return r >= rune('0') && r <= rune('9')
}

func parseButton(input string) (string, func(curr int) int, error) {
	a := ""
	b := ""
	rem := input
	cRune := rune(0)
	for {
		cRune, rem = nextRune(rem)
		if cRune == rune(' ') {
			continue
		}
		if cRune != rune('[') {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Unexpected character encountered: '%c', expected '['", cRune))
		}
		break
	}

	cRune, rem = nextRune(rem)
	if isNumber(cRune) {
		a = string(cRune)
		cRune, rem = nextRune(rem)
		if cRune == rune(']') {
			return rem, func(curr int) int { return Append(curr, a) }, nil
		}
		prevRune := cRune
		cRune, rem = nextRune(rem)
		maybeArrow := string(prevRune) + string(cRune)

		if maybeArrow != "->" {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected the arrow operator ('->'), instead got '%s'", maybeArrow))
		}
		cRune, rem = nextRune(rem)
		if !isNumber(cRune) {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a number as second operand of replacement operation, instead got '%c'", cRune))
		}
		b = string(cRune)
		if cRune, rem = nextRune(rem); cRune != rune(']') {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a ']' to finish off replacement operation, instead got '%c'", cRune))
		}
		return rem, func(curr int) int { return Replace(curr, a, b) }, nil
	}
	if cRune == rune('*') || cRune == rune('/') {
		op := cRune
		opFn := Mult
		if cRune == rune('/') {
			opFn = Div
		}

		if cRune, rem = nextRune(rem); !isNumber(cRune) {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a number following the '%c' operation, instead got '%c'", op, cRune))
		}
		a = string(cRune)

		if cRune, rem = nextRune(rem); cRune != rune(']') {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a ']' to finish off '%c' operation, instead got '%c'", op, cRune))
		}

		return rem, func(curr int) int { return opFn(curr, a) }, nil
	}
	if cRune == rune('o') {
		op := string(cRune) + rem[:2]
		if op != "oct" {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected the 'oct' operator, instead got '%s'", op))
		}
		rem = rem[2:]
		if cRune, rem = nextRune(rem); cRune != rune(']') {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a ']' to finish off 'oct' operation, instead got '%c'", cRune))
		}
		return rem, Oct, nil
	}
	if cRune == rune('b') {
		op := string(cRune) + rem[:3]
		if op != "bksp" {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected the 'bksp' operator, instead got '%s'", op))
		}
		rem = rem[3:]
		if cRune, rem = nextRune(rem); cRune != rune(']') {
			return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Expected a ']' to finish off 'bksp' operation, instead got '%c'", cRune))
		}
		return rem, Backspace, nil
	}
	return rem, func(_ int) int { return 0 }, errors.New(fmt.Sprintf("Unexpected beginning of operation: '%c'", cRune))

}

type button func(curr int) int

func ParseButtons(input string) ([]button, error) {
	var buttons []button
	nextRem := input
	rem := input
	var err error
	var buttonFn button
	for {
		nextRem, buttonFn, err = parseButton(rem)
		if err != nil {
			return nil, errors.New(fmt.Sprintf("%s\n%s\n%s", err.Error(), rem, nextRem))
		}
		rem = nextRem
		buttons = append(buttons, buttonFn)
		if len(strings.Trim(rem, " ")) == 0 {
			break
		}
	}
	return buttons, nil
}

func one(input string) {
	buttons, err := ParseButtons(input)
	if err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		return
	}
	results := make(map[int]bool)
	for i := 0; i < len(buttons); i += 1 {
		iButton := buttons[i]
		for j := 0; j < len(buttons); j += 1 {
			jButton := buttons[j]
			for k := 0; k < len(buttons); k += 1 {
				result := iButton(jButton(buttons[k](0)))
				results[result] = true
			}
		}
	}
	total := 0
	for result, _ := range results {
		total += result
	}
	fmt.Printf("Sum of all reachable numbers is %d\n", total)
}

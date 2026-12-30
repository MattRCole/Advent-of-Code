package main

import (
	"fmt"
	"strings"
)

type Barcode struct {
	Length          int
	Full            string
	UniqueCharCount int
	Sparse          map[int]rune
}

func MakeBarcode(line string) Barcode {
	seenChars := ""
	sparse := make(map[int]rune)
	trimmed := strings.TrimSuffix(line, "\n")
	for idx, cRune := range trimmed {
		if cRune == rune('?') {
			continue
		}
		if !strings.ContainsRune(seenChars, cRune) {
			seenChars += string(cRune)
		}
		sparse[idx] = cRune
	}
	return Barcode{
		Length:          len(trimmed),
		Full:            trimmed,
		UniqueCharCount: len(seenChars),
		Sparse:          sparse,
	}
}

func CalculateBarcodeSteps(barcode Barcode) int {
	if barcode.UniqueCharCount <= 1 {
		return 1
	}
	for groupSize := 2; groupSize < barcode.Length; groupSize += 1 {
		slots := make(map[int]rune)
		earlyExit := false
		for idx, cRune := range barcode.Sparse {
			slotIdx := idx % groupSize
			if slots[slotIdx] == rune(0) {
				slots[slotIdx] = cRune
			} else if slots[slotIdx] != cRune {
				earlyExit = true
				break
			}
		}
		if !earlyExit {
			return groupSize
		}
	}
	return barcode.Length
}

func one(input string) {
	totalSteps := 0
	for barcodeRaw := range strings.Lines(input) {
		barcode := MakeBarcode(barcodeRaw)
		totalSteps += CalculateBarcodeSteps(barcode)

	}
	fmt.Printf("A minimum of %d steps can be used to produce all barcodes.\n", totalSteps)
}

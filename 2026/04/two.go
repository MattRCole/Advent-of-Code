package main

import (
	"fmt"
	"strings"
)

func two(input string) {
	rawBarcode := ""
	for line := range strings.Lines(input) {
		rawBarcode += strings.TrimSuffix(line, "\n")
	}

	barcode := MakeBarcode(rawBarcode)
	fmt.Printf("A minimum of %d steps is needed to process the big barcode.\n", CalculateBarcodeSteps(barcode))
}

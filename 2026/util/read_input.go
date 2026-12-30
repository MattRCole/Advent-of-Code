package util

import (
	"fmt"
	"os"
	"strings"
)

func ReadInput(day int) (string, error) {
	b, err := os.ReadFile(fmt.Sprintf("./%02d/input.txt", day))
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(b), "\n"), err
}

package util

import (
	"fmt"
	"os"
)

func ReadInput(day int) (string, error) {
	b, err := os.ReadFile(fmt.Sprintf("./%02d/input.txt", day))
	if err != nil {
		return "", err
	}
	return string(b), err
}

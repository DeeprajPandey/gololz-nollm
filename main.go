package main

import (
	"fmt"
	"strings"
)

func main() {
	var phrases []string
	for i := 1; i < 5; i++ {
		phrases = append(
			phrases,
			"This has to be the most boring fake text to have been ever written into any instance of vim. If one were to wonder how one can go about proving (or disproving) this particular claim, it will be an exercise in futility",
		)
	}

	output := strings.Join(phrases[:], "; ")
	r, g, b := 255, 215, 0 // yellow

	for j := 0; j < len(output); j++ {
		fmt.Printf("\033[38;2;%d;%d;%dm%c\033[0m", r, g, b, output[j])
	}
}

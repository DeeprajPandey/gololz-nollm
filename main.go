package main

import (
	"fmt"
	"math"
	"strings"
)

func rgb(i int) (int, int, int) {
	f := 0.1
	return int(math.Sin(f*float64(i)+0)*127 + 128),
		int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
		int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}

func main() {
	var phrases []string
	for i := 1; i < 5; i++ {
		phrases = append(
			phrases,
			"This has to be the most boring fake text to have been ever written into any instance of vim. If one were to wonder how one can go about proving (or disproving) this particular claim, it will be an exercise in futility",
		)
	}

	output := strings.Join(phrases[:], "; ")

	for j := 0; j < len(output); j++ {
		r, g, b := rgb(j)
		fmt.Printf("\033[38;2;%d;%d;%dm%c\033[0m", r, g, b, output[j])
	}
	fmt.Println()
}

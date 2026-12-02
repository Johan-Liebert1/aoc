package main

import (
	"fmt"
	"os"
	"strings"
)

func getInput() string {
	f, err := os.ReadFile("./inputs/day2")

	if err != nil {
		panic(err)
	}

	s := string(f)

	return strings.TrimSpace(s)
}

func day2p1() {
	program := getInput()

	// infinitely repeating sequence of roygbvroygbvroygbv...
	sequence := "roygbv"

	// robot alwyas goes to the closest color in the program
	position := 0
	distance := 0

	for i := range program {
		input := program[i]

		// Find the next color
		for {
			position++
			distance++

			if sequence[position % len(sequence)] == input {
				break
			}
		}
	}

	fmt.Printf("Day2P1: %d\n", distance)
}

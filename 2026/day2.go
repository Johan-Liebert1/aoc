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

func findIdx(seq string, ch byte) int {
	for i := range seq {
		if ch == seq[i] {
			return i
		}
	}

	return -1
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
	// 3958
}


func day2p2() {
	program := getInput()

	// infinitely repeating bestSequence of roygbvroygbvroygbv...
	sequence := "roygbv"
	bestSequence := "rvbgyo"

	count := [128]int{}

	for i := range program {
		count[program[i]]++
	}

	total := 0
	toSub := 0
	prev := 0 // starting at red

	for i := range bestSequence {
		if count[bestSequence[i]] == 0 {
			// not in program, simply skip
			continue
		}

		// Find the index in original sequence
		curr := findIdx(sequence, bestSequence[i])

		toSub += (prev - curr + 6) % 6
		total += (count[bestSequence[i]] * 6)

		prev = curr
	}

	total -= toSub

	fmt.Printf("Day2P2: %d\n", total)
}



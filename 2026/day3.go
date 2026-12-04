package main

import (
	"fmt"
	"os"
	"strings"
)

func getInputd3() [][]rune {
	f, err := os.ReadFile("./inputs/day3")

	if err != nil {
		panic(err)
	}

	arr := [][]rune{}

	for _, line := range strings.Split(string(f), "\n") {
		line := strings.TrimSpace(line)

		if len(line) == 0 {
			continue
		}

		a := []rune{}

		for _, char := range line {
			a = append(a, char)
		}

		arr = append(arr, a)
	}

	return arr
}

func makesSquare(r, c int, grid grid) int {
	totalSquares := 0

	// Always just go down and try to find stuff
	for y := r + 1; y < len(grid); y++ {
		if string(grid[y][c]) == "#" {
			// Could be a square

			// Gotta check the same amount of cols to the right
			col := c + (y - r)

			if col >= len(grid[0]) {
				continue
			}

			if string(grid[r][col]) != "#" {
				continue
			}

			// now the final thingy at col and y
			if string(grid[y][col]) != "#" {
				continue
			}

			totalSquares++
		}
	}

	return totalSquares
}

func day3p1() {
	grid := getInputd3()

	total := 0

	for r := range len(grid) {
		for c := range len(grid[0]) {
			if string(grid[r][c]) == "#" {
				total += makesSquare(r, c, grid)
			}
		}
	}

	fmt.Printf("Day3P1: %d\n", total)
}

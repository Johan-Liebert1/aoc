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

func makesSquareAnyOrientation(r, c int, grid grid) int {
	totalSquares := makesSquare(r, c, grid)

	// now check down and to the left
	for y := r + 1; y < len(grid); y++ {
		for x := c - 1; x >= 0; x-- {
			if string(grid[y][x]) != "#" {
				continue
			}

			// found something to the left
			// coordinate of the same thing to the right

			// The amount of columns a point is to the left of
			// the pivot (r, c), becomes the amount of rows down
			// and the amount of rows down, becomes the amount
			// of columns right
			nr := r + (c - x)
			nc := c + (y - r)

			if nr >= len(grid) || nc >= len(grid[0]) || string(grid[nr][nc]) != "#" {
				continue
			}

			// now we have three points

			// for the 4th point it needs to be same
			// distance from the 3rd point, as the
			// second point is to the frist one
			// same amt of columns left, and rows down
			nr = nr + (y - r)
			nc = nc - (c - x)

			if nr >= len(grid) || nc >= len(grid[0]) || string(grid[nr][nc]) != "#" {
				continue
			}

			totalSquares++
		}
	}

	return totalSquares
}

func day3p1() {
	grid := getInputd3()

	PrintGrid(grid)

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

func day3p2() {
	grid := getInputd3()

	total := 0

	for r := range len(grid) {
		for c := range len(grid[0]) {
			if string(grid[r][c]) == "#" {
				total += makesSquareAnyOrientation(r, c, grid)
			}
		}
	}

	fmt.Printf("Day3P1: %d\n", total)
}

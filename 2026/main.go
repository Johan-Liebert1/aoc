package main

import "fmt"

type grid [][]rune

func PrintGrid(grid grid) {
	for _, row := range grid {
		for _, c := range row {
			fmt.Printf("%c ", c)
		}
		fmt.Println()
	}
}

func main() {
	 day3p2()
}

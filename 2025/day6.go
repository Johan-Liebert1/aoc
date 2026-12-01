package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseDay6P1() ([][]uint64, []string) {
	fileR, _ := os.ReadFile("./inputs/day6.txt")
	file := string(fileR)

	numbers := [][]uint64{}
	operators := []string{}

x:
	for line := range strings.SplitSeq(file, "\n") {
		numLine := []uint64{}

		for numStr := range strings.SplitSeq(line, " ") {
			numStr := strings.Trim(numStr, " \t\n")

			if len(numStr) == 0 {
				continue
			}

			num, err := strconv.ParseUint(numStr, 10, 64)

			// We're at the operators
			if err != nil {
				for opStr := range strings.SplitSeq(line, " ") {
					opStr := strings.Trim(opStr, " \t\n")

					if len(opStr) == 0 {
						continue
					}

					operators = append(operators, opStr)
				}

				break x
			}

			numLine = append(numLine, num)
		}

		numbers = append(numbers, numLine)
	}

	return numbers, operators
}

func parseDay6P2() ([][]string, []string) {
	fileR, _ := os.ReadFile("./inputs/day6.txt")
	file := string(fileR)

	numbersRawStr := [][]string{}
	operators := []string{}

x:
	for line := range strings.SplitSeq(file, "\n") {
		numLine := []string{}

		for numStrRaw := range strings.SplitSeq(line, " ") {
			numStr := strings.Trim(numStrRaw, " \t\n")

			if len(numStr) == 0 {
				continue
			}

			_, err := strconv.ParseUint(numStr, 10, 64)

			// We're at the operators
			if err != nil {
				for opStr := range strings.SplitSeq(line, " ") {
					opStr := strings.Trim(opStr, " \t\n")

					if len(opStr) == 0 {
						continue
					}

					operators = append(operators, opStr)
				}

				break x
			}

			numLine = append(numLine, numStrRaw)
		}

		numbersRawStr = append(numbersRawStr, numLine)
	}

	return numbersRawStr, operators
}

func operate(thingies []uint64, op string) uint64 {
	switch op {
	case "*":
		{
			var t uint64 = 1

			for _, n := range thingies {
				t *= n
			}

			return t
		}

	case "+":
		{
			var t uint64 = 0

			for _, n := range thingies {
				t += n
			}

			return t
		}

	default:
		{
			panic(fmt.Sprintf("Op %v unknown", op))
		}
	}
}

func Day6P1() {
	numbers, operators := parseDay6P1()

	var finalTotal uint64 = 0

	for col, op := range operators {
		thingies := []uint64{}

		for _, nRow := range numbers {
			thingies = append(thingies, nRow[col])
		}

		finalTotal += operate(thingies, op)

	}

	fmt.Println("Day6P1: ", finalTotal)
}

func Day6P2() {
	numbersRawStr, operators := parseDay6P2()

	// for r := range numbersRawStr {
	// 	for c := range numbersRawStr[r] {
	// 		fmt.Printf("'%s'", numbersRawStr[r][c])
	// 	}
	// 	fmt.Println()
	// }

	var finalTotal uint64 = 0

	for col := range numbersRawStr[0] {
		op := operators[col]

		var total uint64 = 0

		if op == "*" {
			total = 1
		}

		length := 0

		for row := range numbersRawStr {
			length = max(length, len(numbersRawStr[row][col]))
		}

		length--

		number := ""

		for row := range numbersRawStr {
			numStr := numbersRawStr[row][col]

			if length >= len(numStr) {
				number += string(numStr[len(numStr)-1])
			} else if length < 0 {
				number += ""
			} else {
				number += string(numStr[length])
			}

			length--
		}

		fmt.Printf("col: %d, number: %s\n", col, number)

		n, _ := strconv.ParseUint(number, 10, 64)

		if op == "*" {
			total *= n
		} else {
			total += n
		}

		finalTotal += total
	}

	fmt.Println("Day6P2: ", finalTotal)
}

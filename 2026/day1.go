package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getData() string {
	f, err := os.ReadFile("./inputs/day1")

	if err != nil {
		panic(err)
	}

	return string(f)
}

func day1p1() {
	data := getData()

	mapp := [1000]int{}

	for _, s := range strings.Split(data, "\n") {
		i, _ := strconv.Atoi(s)
		mapp[i] += 1
	}

	var total uint64 = 1

	alreadyFound := []int{}

	for range 3 {
		maxYet := 0
		maxTimes := 0

		for i, num := range mapp {
			found := false

			for _, v := range alreadyFound {
				if v == i {
					found = true
					break
				}
			}

			if !found && num > maxTimes {
				maxYet = i
				maxTimes = num
			}
		}

		total *= uint64(maxYet)

		alreadyFound = append(alreadyFound, maxYet)
	}

	fmt.Printf("Day1P1: %d\n", total)
}


func day1p2() {
	data := getData()

	mapp := [1000]int{}

	for _, s := range strings.Split(data, "\n") {
		if len(strings.TrimSpace(s)) == 0 {
			continue
		}

		i, _ := strconv.Atoi(s)
		mapp[i] += 1
	}

	for i := range mapp {
		if mapp[i] == 0 {
			mapp[i] = 100_000_0
		}
	}

	var total uint64 = 1

	alreadyFound := []int{}

	for range 3 {
		minYet := 0
		minTimes := 100_000

		for number, numTimes := range mapp {
			found := false

			for _, foundNumber := range alreadyFound {
				if foundNumber == number {
					found = true
					break
				}
			}

			if !found && numTimes <= minTimes {
				minYet = number
				minTimes = numTimes
			}
		}

		total *= uint64(minYet)

		alreadyFound = append(alreadyFound, minYet)
	}

	fmt.Printf("Day1P2: %d\n", total)
}

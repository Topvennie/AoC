package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var part int
	var input string
	flag.IntVar(&part, "p", 1, "Part 1 or 2")
	flag.StringVar(&input, "i", "input.txt", "Location of the input file")
	flag.Parse()

	file, _ := os.ReadFile(input)
	data := strings.TrimSpace(string(file))

	fmt.Printf("Running part: %d with input file: %s\n", part, input)

	if part == 1 {
		solve1(data)
	} else {
		solve2(data)
	}
}

type count struct {
	number int
	amount int
}

func solve1(input string) {
	lines := strings.Split(input, "\n")

	counts := make(map[int]int)

	for _, lineStr := range lines {
		line, _ := strconv.Atoi(lineStr)
		counts[line]++
	}

	first := count{}
	second := count{}
	third := count{}

	for k, v := range counts {
		switch {
		case v > first.amount:
			if k == first.number {
				continue
			}
			third = second
			second = first
			first = count{number: k, amount: v}
		case v > second.amount:
			if k == second.number {
				continue
			}
			third = second
			second = count{number: k, amount: v}
		case v > third.amount:
			if k == third.number {
				continue
			}
			third = count{number: k, amount: v}
		}
	}

	fmt.Printf("Numbers: %d, %d, %d\nTotal: %d\n", first.number, second.number, third.number, first.number*second.number*third.number)
}

func solve2(input string) {
	lines := strings.Split(input, "\n")

	counts := make(map[int]int)

	for _, lineStr := range lines {
		line, _ := strconv.Atoi(lineStr)
		counts[line]++
	}

	first := count{}
	second := count{}
	third := count{}

	for k, v := range counts {
		switch {
		case v < first.amount || first.amount == 0:
			if k == first.number {
				continue
			}
			third = second
			second = first
			first = count{number: k, amount: v}
		case v < second.amount || second.amount == 0:
			if k == second.number {
				continue
			}
			third = second
			second = count{number: k, amount: v}
		case v < third.amount || third.amount == 0:
			if k == third.number {
				continue
			}
			third = count{number: k, amount: v}
		}
	}

	fmt.Printf("Numbers: %d, %d, %d\nTotal: %d\n", first.number, second.number, third.number, first.number*second.number*third.number)
}

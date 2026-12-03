package main

import (
	"fmt"
	"os"

	"adventofcode/day01"
	"adventofcode/day02"
	"adventofcode/day03"
)

func read(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func main() {
	// Day 1
	input := read("day01/input.txt")
	fmt.Println("day 1 part 1:", day01.Part1(input))
	fmt.Println("day 1 part 2:", day01.Part2(input))

	// Day 2
	input = read("day02/input.txt")
	fmt.Println("day 2 part 1:", day02.Part1(input))
	// fmt.Println("day 2 part 2:", day02.Part2(input))

	// Day 3
	input = read("day03/input.txt")
	fmt.Println("day 3 part 1:", day03.Part1(input))
	// fmt.Println("day 3 part 2:", day03.Part2(input))
}

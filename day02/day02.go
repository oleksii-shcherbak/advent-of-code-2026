package day02

import "strings"

func Part1(input string) (result int) {
	colors := "roygbv"
	current := 0

	for _, c := range input {
		target := strings.IndexRune(colors, c)
		if target == -1 {
			continue
		}

		dist := (target - current + 6) % 6
		if dist == 0 {
			dist = 6
		}

		result += dist
		current = target
	}

	return
}

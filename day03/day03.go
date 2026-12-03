package day03

import "strings"

func Part1(input string) (count int) {
	grid := strings.Fields(input)
	rows := len(grid)
	cols := len(grid[0])

	for row := range rows {
		for col := range cols {
			if grid[row][col] != '#' {
				continue
			}
			for side := 1; row+side < rows && col+side < cols; side++ {
				if grid[row][col+side] == '#' && grid[row+side][col] == '#' && grid[row+side][col+side] == '#' {
					count++
				}
			}
		}
	}

	return
}

// (r, c)  ─── s ───  (r, c+s)
//   │                   │
//   s                   s
//   │                   │
// (r+s, c) ─────── (r+s, c+s)

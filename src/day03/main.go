package main

import (
	"advent2025/pkg/file"
	"fmt"
	"path/filepath"
)

func isAngledSquares(s []string, x, y int) int {
	counter := 0
	for yy := y; yy < len(s); yy++ {
		for xx := x + 1; xx < len(s[y]); xx++ {
			if s[yy][xx] == '#' {
				dx := xx - x
				dy := yy - y
				if ((x-dy >= 0) && (y+dx < len(s)) && s[y+dx][x-dy] == '#') &&
					((xx-dy >= 0) && (yy+dx < len(s)) && s[yy+dx][xx-dy] == '#') {
					counter++
				}
			}
		}
	}
	return counter
}

func isSquare(s []string, x, y int) int {
	var maxCount, counter int
	if len(s)-y > len(s[y])-x {
		maxCount = len(s[y]) - x
	} else {
		maxCount = len(s) - y
	}
	for i := 1; i < maxCount; i++ {
		if s[y][x+i] == '#' && s[y+i][x+i] == '#' && s[y+i][x] == '#' {
			counter++
		}
	}
	return counter
}

func getSquares(s []string, searchFunc func([]string, int, int) int) int {
	numSquares := 0
	for y := 0; y < len(s); y++ {
		for x := 0; x < len(s[y]); x++ {
			if s[y][x] == '#' {
				numSquares += searchFunc(s, x, y)
			}
		}
	}
	return numSquares
}

func main() {
	absPathName, _ := filepath.Abs("src/day03/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getSquares(output, isSquare))
	fmt.Println(getSquares(output, isAngledSquares))
}

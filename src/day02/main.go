package main

import (
	"advent2025/pkg/file"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func getMaxDistance(s []string) int {
	pattern := []string{"r", "v", "b", "g", "y", "o"}
	p := s[0] // program
	m := map[string]int{}
	for i := 0; i < len(p); i++ {
		m[string(p[i])] += 1
	}
	program := make([]string, 0, len(p))
	for i := 0; i < len(pattern); i++ {
		for j := 0; j < m[pattern[i]]; j++ {
			program = append(program, pattern[i])
		}
	}
	return getDistance([]string{strings.Join(program, "")})
}

func getDistance(s []string) int {
	pattern := []string{"r", "o", "y", "g", "b", "v"}
	j := 0    // current position
	d := 0    // total distance
	p := s[0] // program
	for i := 0; i < len(p); i++ {
		k := slices.Index(pattern, string(p[i]))
		if k > j {
			d += k - j
		} else {
			d += 6 - (j - k)
		}
		j = k
	}
	return d
}

func main() {
	absPathName, _ := filepath.Abs("src/day02/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getDistance(output))
	fmt.Println(getMaxDistance(output))
}

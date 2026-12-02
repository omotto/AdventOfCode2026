package main

import (
	"advent2025/pkg/file"
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func getMaxDistance3(s []string) int {
	pattern := []string{"r", "v", "b", "g", "y", "o"}
	p := s[0] // program
	m := map[string]int{}
	for i := 0; i < len(p); i++ {
		m[string(p[i])] += 1
	}
	/*
		a := m["r"] * 6
		b := (m["v"]-1)*6 + 5
		c := (m["b"]-1)*6 + 5
		d := (m["g"]-1)*6 + 5
		e := (m["y"]-1)*6 + 5
		f := (m["o"]-1)*6 + 5
		return a + b + c + d + e + f
	*/
	isLast := false
	d := 0
	for i := len(pattern) - 1; i >= 0; i-- {
		if i == 0 {
			d += m[pattern[i]] * 6
		} else if m[pattern[i]] == 0 {
			if isLast {
				d += (m[pattern[i]]-1)*6 + 5
			}
		} else {
			isLast = true
			d += (m[pattern[i]]-1)*6 + 5
		}
	}
	return d
}

func getMaxDistance2(s []string) int {
	pattern := map[string]int{"r": 6, "v": 5, "b": 4, "g": 3, "y": 2, "o": 1}
	slice := strings.Split(s[0], "")
	slices.SortFunc(slice, func(a, b string) int {
		return cmp.Compare(pattern[b], pattern[a])
	})
	return getDistance([]string{strings.Join(slice, "")})
}

func getMaxDistance(s []string) int {
	pattern := []string{"r", "v", "b", "g", "y", "o"}
	p := s[0] // program
	m := map[string]int{}
	for i := 0; i < len(p); i++ {
		m[string(p[i])] += 1
	}
	program := make([]string, 0, len(p))
	for _, v := range pattern {
		for j := 0; j < m[v]; j++ {
			program = append(program, v)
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
	fmt.Println(getMaxDistance2(output))
	fmt.Println(getMaxDistance3(output))
}

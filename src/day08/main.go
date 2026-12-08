package main

import (
	"advent2026/pkg/file"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func getPassword(s []string) string {
	seed := []rune(strings.TrimPrefix(s[0], "Seed: "))
	start, _ := strconv.Atoi(strings.TrimPrefix(s[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimPrefix(s[2], "Password length: "))
	for idx := 0; idx < start+length; idx++ {
		values := make([]rune, idx+1)
		_ = copy(values, seed[idx:idx+idx+1])
		slices.Reverse(values)
		seed = append(seed, values...)
	}
	return string(seed[start-1 : start+length-1])
}

func getPassword2(s []string, a int) string {
	seed := []rune(strings.TrimPrefix(s[0], "Seed: "))
	start, _ := strconv.Atoi(strings.TrimPrefix(s[1], "Password start: "))
	start += a
	length, _ := strconv.Atoi(strings.TrimPrefix(s[2], "Password length: "))
	seedLen := len(seed)
	var password []rune
	for idx := start; idx < start+length; idx++ {
		// https://en.wikipedia.org/wiki/Triangular_number
		// find character in seed with are in the idx position
		n := idx
		for n > seedLen {
			n -= seedLen
			invTri := int(math.Ceil((math.Sqrt(float64(8*n+1)) - 1) / 2))
			tri := invTri * (invTri + 1) / 2
			n = invTri + (tri - n)
		}
		password = append(password, seed[n-1])
	}
	return string(password)
}

func main() {
	absPathName, _ := filepath.Abs("src/day08/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getPassword(output))
	fmt.Println(getPassword2(output, 100000000000000))
}

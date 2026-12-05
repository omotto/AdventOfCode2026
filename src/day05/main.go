package main

import (
	"advent2026/pkg/file"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func process(input int, s string) int {
	var a, b, result int
	if n, _ := fmt.Sscanf(s, "[%d->%d]", &a, &b); n == 2 {
		result, _ = strconv.Atoi(strings.Replace(strconv.Itoa(input), strconv.Itoa(a), strconv.Itoa(b), -1))
	} else if n, _ := fmt.Sscanf(s, "[%d]", &a); n == 1 {
		result = input*10 + a
	} else if n, _ := fmt.Sscanf(s, "[*%d]", &a); n == 1 {
		result = input * a
	} else if n, _ := fmt.Sscanf(s, "[/%d]", &a); n == 1 {
		result = input / a
	} else if s == "[bksp]" {
		result = input / 10
	} else if s == "[oct]" {
		result, _ = strconv.Atoi(strconv.FormatInt(int64(input), 8))
	}
	return result
}

func getSumRecursive(currentValue int, buttons []string, distinct map[int]struct{}, depth int) int {
	result := 0
	if depth > 0 {
		if _, ok := distinct[currentValue]; !ok {
			distinct[currentValue] = struct{}{}
			result += currentValue
		}
	}
	if depth == 3 {
		return result
	}
	for _, button := range buttons {
		result += getSumRecursive(process(currentValue, button), buttons, distinct, depth+1)
	}
	return result
}

func getSumButtonsRecursive(s []string) int {
	opts := strings.Split(s[0], " ")
	visited := make(map[int]struct{})
	return getSumRecursive(0, opts, visited, 0)
}

func getSumButtons(s []string) int {
	result := 0
	opts := strings.Split(s[0], " ")
	visited := map[int]struct{}{}
	for i, _ := range opts {
		r1 := process(0, opts[i])
		for j, _ := range opts {
			r2 := process(r1, opts[j])
			for k, _ := range opts {
				r3 := process(r2, opts[k])
				if _, ok := visited[r3]; !ok {
					result += r3
					visited[r3] = struct{}{}
				}
			}
		}
	}
	return result
}

// BFS
func getSumButtons2(s []string) int {
	visited := make(map[int]struct{})
	queue := []int{0}
	visited[0] = struct{}{}
	opts := strings.Split(s[0], " ")
	result := 0
	for len(queue) > 0 {
		currentNumber := queue[0]
		queue = queue[1:] // remove the first element I took
		for _, opt := range opts {
			nextNumber := process(currentNumber, opt)
			if nextNumber > 9999 { // higher than 4 digits
				continue
			}
			if _, ok := visited[nextNumber]; !ok {
				visited[nextNumber] = struct{}{}
				queue = append(queue, nextNumber)
				result += nextNumber
			}
		}
	}
	return result
}

func main() {
	absPathName, _ := filepath.Abs("src/day05/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getSumButtonsRecursive(output))
	fmt.Println(getSumButtons(output))
	fmt.Println(getSumButtons2(output))
}

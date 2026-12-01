package main

import (
	"advent2025/pkg/file"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
)

func getMultThreeMostCommonNumber(s []string) int {
	m := map[int]int{}
	for _, v := range s {
		i, _ := strconv.Atoi(v)
		m[i]++
	}
	type kv struct {
		key   int
		value int
	}
	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].value > ss[j].value
	})
	return ss[0].key * ss[1].key * ss[2].key
}

func getMultThreeLessCommonNumber(s []string) int {
	m := map[int]int{}
	for _, v := range s {
		i, _ := strconv.Atoi(v)
		m[i]++
	}
	type kv struct {
		key   int
		value int
	}
	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].value < ss[j].value
	})
	return ss[0].key * ss[1].key * ss[2].key
}

func main() {
	absPathName, _ := filepath.Abs("src/day01/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getMultThreeMostCommonNumber(output))
	fmt.Println(getMultThreeLessCommonNumber(output))
}

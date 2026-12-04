package main

import (
	"advent2026/pkg/file"
	"fmt"
	"math"
	"path/filepath"
	"strings"
)

func getTotalNumberInstructions(s []string) int {
	total := 0
	for _, i := range s { // each instruction
		for p := 1; p <= len(i); p++ { // split instruction in different equal blocks size p
			numBlocks := int(math.Ceil(float64(len(i)) / float64(p)))
			var blocks []string
			for j := 0; j < numBlocks; j++ {
				begin := j * p
				end := j*p + p
				rep := 0
				if end > len(i) {
					rep = end - len(i)
					end = len(i)
				}
				block := i[begin:end] + strings.Repeat("?", rep)
				blocks = append(blocks, block)
			}
			equals := true
			prev := strings.Repeat("?", p)
			for _, block := range blocks {
				for j := 0; j < len(block); j++ {
					if block[j] != '?' {
						if prev[j] != '?' && block[j] != prev[j] {
							equals = false
							break
						} else if prev[j] == '?' {
							a := []rune(prev)
							b := []rune(block)
							a[j] = b[j]
							prev = string(a)
						}
					}
				}
				if !equals {
					break
				}
			}
			if equals {
				total += p
				break
			}
		}
	}
	return total
}

func getTotalNumberInstructions2(s []string) int {
	barCode := strings.Join(s, "")
	return getTotalNumberInstructions([]string{barCode})
}

func main() {
	absPathName, _ := filepath.Abs("src/day04/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getTotalNumberInstructions(output))
	fmt.Println(getTotalNumberInstructions2(output))
}

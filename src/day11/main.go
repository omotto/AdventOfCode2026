package main

import (
	"advent2026/pkg/file"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	ADD = iota
	SUB_FROM
)

type instruction struct {
	operation int    // "ADD" (acc + value) o "SUB_FROM" (value - acc)
	value     int    // value
	condOp    string // ">" , "<" , none
	condValue int    // conditional value
}

func decode(line string) instruction {
	fields := strings.Fields(line) // split by spaces
	var inst instruction
	// parse operation
	if fields[2] == "acc" { // acc = acc + <Value>
		val, _ := strconv.Atoi(fields[4])
		inst.operation = ADD
		inst.value = val
	} else { // acc = <Value> - acc
		val, _ := strconv.Atoi(fields[2])
		inst.operation = SUB_FROM
		inst.value = val
	}
	// parse conditional
	if len(fields) == 9 && fields[5] == "if" {
		condVal, _ := strconv.Atoi(fields[8])
		inst.condOp = fields[7]
		inst.condValue = condVal
	}
	return inst
}

func execute(inst instruction, acc int) int {
	// execute conditional
	switch inst.condOp {
	case ">":
		if inst.condValue >= acc {
			return acc
		}
	case "<":
		if inst.condValue <= acc {
			return acc
		}
	}
	// execute operation
	switch inst.operation {
	case ADD:
		acc = acc + inst.value
	case SUB_FROM:
		acc = inst.value - acc
	}
	return acc
}

func getIDLocation(s []string, itemNumber int) int {
	acc := itemNumber
	for _, op := range s {
		inst := decode(op)
		acc = execute(inst, acc)
	}
	return acc
}

// --

type interval struct {
	min, max int
}

func countInitialIDs(instructions []string, targetAcc int) int {
	// start with one single interval number [2026, 2026]
	intervals := []interval{{min: targetAcc, max: targetAcc}}
	// check instruction from bottom (known targetAcc) -> up
	for i := len(instructions) - 1; i >= 0; i-- {
		inst := decode(instructions[i])
		var nextAccs []interval
		for _, period := range intervals {
			var prevAccs interval
			switch inst.operation {
			case ADD:
				prevAccs = interval{
					min: period.min - inst.value,
					max: period.max - inst.value,
				}
			case SUB_FROM:
				prevAccs = interval{
					min: inst.value - period.max,
					max: inst.value - period.min,
				}
			}
			// -- first branch from conditional
			switch inst.condOp {
			case ">": // intersect Greater Or Equal
				if inst.condValue+1 > prevAccs.min {
					prevAccs.min = inst.condValue + 1
				}
			case "<": // intersect Less Or Equal
				if inst.condValue-1 < prevAccs.max {
					prevAccs.max = inst.condValue - 1
				}
			}
			if prevAccs.min <= prevAccs.max {
				nextAccs = append(nextAccs, prevAccs)
			}
			// -- second branch from conditional
			if inst.condOp != "" {
				notExecuted := period
				switch inst.condOp {
				case ">": // intersect Less Or Equal
					if inst.condValue < notExecuted.max {
						notExecuted.max = inst.condValue
					}
				case "<": // intersect Greater Or Equal
					if inst.condValue > notExecuted.min {
						notExecuted.min = inst.condValue
					}
				}
				if notExecuted.min <= notExecuted.max {
					nextAccs = append(nextAccs, notExecuted)
				}
			}
		}
		// merge overlapped intervals
		intervals = mergeIntervals(nextAccs)
	}
	// return all initial Accs from all possible intervals
	var totalIDs int
	for _, period := range intervals {
		totalIDs += period.max - period.min + 1
	}
	return totalIDs
}

// mergeIntervals sort, join and merge overlapped intervals
func mergeIntervals(intervals []interval) []interval {
	// if there is one single interval, nothing to do
	if len(intervals) <= 1 {
		return intervals
	}
	// sort intervals
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i].min == intervals[j].min {
			return intervals[i].max < intervals[j].max
		}
		return intervals[i].min < intervals[j].min
	})
	// merge or join
	merged := []interval{intervals[0]}
	for _, curr := range intervals[1:] {
		last := &merged[len(merged)-1]
		// if continuous or overlapped intervals
		if curr.min <= last.max+1 {
			if curr.max > last.max {
				last.max = curr.max
			}
		} else {
			merged = append(merged, curr)
		}
	}
	return merged
}

func main() {
	absPathName, _ := filepath.Abs("src/day11/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getIDLocation(output, 2026))
	fmt.Println(countInitialIDs(output, 2026))

}

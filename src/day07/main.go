package main

import (
	"advent2026/pkg/file"
	"fmt"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
)

type coord struct {
	X, Y int
}

func recursive(location string, locations map[string]string, visited map[string]coord) coord {
	// if already checked return the coordinates
	if coordinates, exist := visited[location]; exist {
		return coordinates
	}
	// Decode location instructions
	instruction := locations[location]
	switch {
	case strings.HasPrefix(instruction, "at "):
		strCoords := strings.Split(strings.TrimPrefix(instruction, "at "), ",")
		x, _ := strconv.Atoi(strCoords[0])
		y, _ := strconv.Atoi(strCoords[1])
		return coord{x, y}
	case strings.HasPrefix(instruction, "between "):
		dependencies := strings.Split(strings.TrimPrefix(instruction, "between "), " and ")
		coord0 := recursive(dependencies[0], locations, visited)
		coord1 := recursive(dependencies[1], locations, visited)
		return coord{coord0.X + (coord1.X-coord0.X)/2, coord0.Y + (coord1.Y-coord0.Y)/2}
	default:
		parts := strings.Split(instruction, " from ")
		coord1 := recursive(parts[1], locations, visited)
		strCoords := strings.Split(parts[0], ",")
		x, _ := strconv.Atoi(strCoords[0])
		y, _ := strconv.Atoi(strCoords[1])
		coord0 := coord{x, y}
		return coord{coord1.X + coord0.X, coord1.Y + coord0.Y}
	}
}

func getCoordinates(s []string) coord {
	locations := map[string]string{}
	for _, v := range s {
		ss := strings.Split(v, " is ")
		locations[ss[0]] = ss[1]
	}
	visited := map[string]coord{}
	return recursive("SHOVEL", locations, visited)
}

func main() {
	absPathName, _ := filepath.Abs("src/day07/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getCoordinates(output))
	fmt.Println(getCoordinates2(output))
}

func getCoordinates2(input []string) coord {
	x, y, _ := solveEquationSystem(input, "X")
	return coord{x, y}
}

type Pivot struct {
	Row  map[string]*big.Rat
	X, Y *big.Rat
}

func addEquation(rawRow map[string]int64, rawX, rawY int64, pivotOrder *[]string, pivots *map[string]Pivot) error {
	row := make(map[string]*big.Rat)
	for name, coeff := range rawRow {
		if coeff != 0 {
			row[name] = big.NewRat(coeff, 1)
		}
	}
	row, x, y := reduceEquation(row, big.NewRat(rawX, 1), big.NewRat(rawY, 1), *pivotOrder, *pivots)
	if len(row) == 0 {
		if x.Sign() != 0 || y.Sign() != 0 {
			return fmt.Errorf("inconsistent equations")
		}
		return nil
	}
	var (
		pivot  string
		factor *big.Rat
	)
	for k, v := range row {
		pivot = k
		factor = new(big.Rat).Set(v)
		break
	}
	for name, coeff := range row {
		coeff.Quo(coeff, factor)
		row[name] = coeff
	}
	x.Quo(x, factor)
	y.Quo(y, factor)
	(*pivots)[pivot] = Pivot{Row: row, X: x, Y: y}
	*pivotOrder = append(*pivotOrder, pivot)
	return nil
}

func reduceEquation(row map[string]*big.Rat, x, y *big.Rat, pivotOrder []string, pivots map[string]Pivot) (map[string]*big.Rat, *big.Rat, *big.Rat) {
	for _, pivot := range pivotOrder {
		factor, exists := row[pivot]
		if !exists {
			continue
		}
		f := new(big.Rat).Set(factor)
		p := pivots[pivot]
		for name, coeff := range p.Row {
			term := new(big.Rat).Mul(f, coeff)
			if cur, ok := row[name]; ok {
				cur.Sub(cur, term)
				if cur.Sign() == 0 {
					delete(row, name)
				}
			} else {
				row[name] = new(big.Rat).Neg(term)
			}
		}
		x.Sub(x, new(big.Rat).Mul(f, p.X))
		y.Sub(y, new(big.Rat).Mul(f, p.Y))
	}
	return row, x, y
}

func solveEquationSystem(instructions []string, goal string) (int, int, error) {
	pivots := make(map[string]Pivot)
	var pivotOrder []string
	// generate equations from incoming instructions
	for _, line := range instructions {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, " is ")
		name := parts[0]
		tokens := strings.Fields(parts[1])
		switch tokens[0] {
		case "at":
			coords := strings.Split(tokens[1], ",")
			x, _ := strconv.ParseInt(coords[0], 10, 64)
			y, _ := strconv.ParseInt(coords[1], 10, 64)
			if err := addEquation(map[string]int64{name: 1}, x, y, &pivotOrder, &pivots); err != nil {
				return 0, 0, err
			}
		case "between":
			row := map[string]int64{name: 2}
			row[tokens[1]] -= 1
			row[tokens[3]] -= 1
			if err := addEquation(row, 0, 0, &pivotOrder, &pivots); err != nil {
				return 0, 0, err
			}
		default: // [offset, "from", reference]
			offsets := strings.Split(tokens[0], ",")
			dx, _ := strconv.ParseInt(offsets[0], 10, 64)
			dy, _ := strconv.ParseInt(offsets[1], 10, 64)
			row := map[string]int64{name: 1}
			row[tokens[2]] -= 1
			if err := addEquation(row, dx, dy, &pivotOrder, &pivots); err != nil {
				return 0, 0, err
			}
		}
	}
	remaining, x, y := reduceEquation(
		map[string]*big.Rat{goal: big.NewRat(1, 1)},
		big.NewRat(0, 1),
		big.NewRat(0, 1),
		pivotOrder, pivots)
	if len(remaining) > 0 {
		return 0, 0, fmt.Errorf("%s not unique determiner", goal)
	}
	x.Neg(x)
	y.Neg(y)
	return int(x.Num().Int64()), int(y.Num().Int64()), nil
}

package main

import (
	"advent2026/pkg/file"
	"fmt"
	"math"
	"path/filepath"
)

type coord struct {
	x, y int
}

func solveRegion(grid []string) int {
	var robots, shelters []coord
	maxY, maxX := len(grid), len(grid[0])
	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if grid[y][x] == '@' {
				robots = append(robots, coord{x, y})
			} else if grid[y][x] == 'S' {
				shelters = append(shelters, coord{x, y})
			}
		}
	}
	distMatrix := make([][]int, len(robots))
	for idx, robot := range robots {
		distMatrix[idx] = bfs(grid, robot.x, robot.y, shelters)
	}
	usedShelters := make([]bool, len(shelters))
	return findMinSteps(0, distMatrix, usedShelters)
}

func findMinSteps(robotIdx int, distMatrix [][]int, usedShelters []bool) int {
	if robotIdx == len(distMatrix) {
		return 0
	}
	minTotal := math.MaxInt
	for shelterIdx, distance := range distMatrix[robotIdx] {
		if !usedShelters[shelterIdx] && distance != math.MaxInt {
			usedShelters[shelterIdx] = true
			// for the other robots
			remainingSteps := findMinSteps(robotIdx+1, distMatrix, usedShelters)
			if remainingSteps != math.MaxInt && distance+remainingSteps < minTotal {
				minTotal = distance + remainingSteps
			}
			usedShelters[shelterIdx] = false
		}
	}
	return minTotal
}

func bfs(grid []string, sx, sy int, shelters []coord) []int {
	// grid boundaries
	maxY, maxX := len(grid), len(grid[0])
	// set visited nodes
	visited := make([][]bool, maxY)
	for i := range visited {
		visited[i] = make([]bool, maxX)
	}
	// init results
	distances := make([]int, len(shelters))
	for i := 0; i < len(shelters); i++ {
		distances[i] = math.MaxInt
	}
	// Left, Right, Up, Down
	directions := []coord{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	// create queue
	type node struct {
		x, y, distance int
	}
	queue := []node{{sx, sy, 0}}
	visited[sy][sx] = true
	// go through....
	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]
		for idx, shelter := range shelters {
			if currentNode.x == shelter.x && currentNode.y == shelter.y {
				distances[idx] = currentNode.distance
			}
		}
		for _, direction := range directions {
			y, x := currentNode.y+direction.y, currentNode.x+direction.x
			if y >= 0 && y < maxY && x >= 0 && x < maxX && !visited[y][x] && grid[y][x] != '#' {
				visited[y][x] = true
				queue = append(queue, node{x, y, currentNode.distance + 1})
			}
		}
	}
	return distances
}

func getMinimumInstructionsProduct(lines []string) int {
	var (
		regions   [][]string
		regionIdx = 0
	)
	regions = append(regions, make([]string, 0))
	for _, line := range lines {
		if len(line) == 0 {
			regions = append(regions, make([]string, 0))
			regionIdx++
			continue
		}
		regions[regionIdx] = append(regions[regionIdx], line)
	}
	totalProduct := 1
	for _, grid := range regions {
		totalProduct *= solveRegion(grid)
	}
	return totalProduct
}

func main() {
	absPathName, _ := filepath.Abs("src/day10/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getMinimumInstructionsProduct(output))
	//fmt.Println(SolvePart2(output))
}

package main

import (
	"advent2026/pkg/file"
	"container/heap"
	"fmt"
	"math"
	"path/filepath"
	"slices"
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

//--

type item struct {
	robots []int
	g, f   int
}

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

func solveBroadcastAStar(grid []string) int {
	maxY, maxX := len(grid), len(grid[0])
	size := maxY * maxX

	walls := make([]bool, size)
	shelters := make([]bool, size)
	var startRobots []int
	var shelterPositions []int

	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			xy := y*maxX + x
			switch grid[y][x] {
			case '#':
				walls[xy] = true
			case 'S':
				shelters[xy] = true
				shelterPositions = append(shelterPositions, xy)
			case '@':
				startRobots = append(startRobots, xy)
			}
		}
	}

	slices.Sort(startRobots)
	deltas := []int{-maxX, maxX, -1, 1}

	// calculate minimumm distance from each node to the shelters (BFS inverso)
	minDist := computeMinDist1D(size, walls, shelterPositions, deltas)
	heuristic := func(robots []int) int {
		maxD := 0
		for _, pos := range robots {
			if minDist[pos] > maxD {
				maxD = minDist[pos]
			}
		}
		return maxD
	}

	startKey := encodeState(startRobots)
	bestG := map[string]int{startKey: 0}

	pq := &minHeap{{robots: startRobots, g: 0, f: heuristic(startRobots)}}
	heap.Init(pq)

	occupied := make([]bool, size)

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(item)
		currKey := encodeState(curr.robots)

		if curr.g > bestG[currKey] {
			continue
		}

		if areAllRobotsInShelter(curr.robots, shelters) {
			return curr.g
		}

		for _, delta := range deltas {
			nextRobots := moveAll(curr.robots, delta, walls, occupied)
			nextKey := encodeState(nextRobots)
			nextG := curr.g + 1

			if prevG, exists := bestG[nextKey]; !exists || nextG < prevG {
				bestG[nextKey] = nextG
				heap.Push(pq, item{
					robots: nextRobots,
					g:      nextG,
					f:      nextG + heuristic(nextRobots),
				})
			}
		}
	}

	return -1
}

func computeMinDist1D(size int, walls []bool, shelters []int, deltas []int) []int {
	distances := make([]int, size)
	for idx := 0; idx < size; idx++ {
		distances[idx] = math.MaxInt32
	}

	queue := slices.Clone(shelters)
	for _, s := range shelters {
		distances[s] = 0
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, d := range deltas {
			next := curr + d
			if next >= 0 && next < size && !walls[next] && distances[next] > distances[curr]+1 {
				distances[next] = distances[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return distances
}

func moveAll(robots []int, delta int, walls, occupied []bool) []int {
	next := slices.Clone(robots)

	start, end, step := 0, len(next), 1
	if delta > 0 {
		start, end, step = len(next)-1, -1, -1
	}

	for _, pos := range next {
		occupied[pos] = true
	}

	for i := start; i != end; i += step {
		pos := next[i]
		target := pos + delta
		if !walls[target] && !occupied[target] {
			occupied[pos] = false
			next[i] = target
			occupied[target] = true
		}
	}

	for _, pos := range next {
		occupied[pos] = false
	}

	slices.Sort(next)
	return next
}

func encodeState(robots []int) string {
	buf := make([]byte, len(robots)*2)
	for i, pos := range robots {
		buf[i*2] = byte(pos >> 8)
		buf[i*2+1] = byte(pos)
	}
	return string(buf)
}

func areAllRobotsInShelter(robots []int, shelters []bool) bool {
	for _, pos := range robots {
		if !shelters[pos] {
			return false
		}
	}
	return true
}

func getMinimumInstructionsForAllProduct(lines []string) int {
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
		steps := solveBroadcastAStar(grid)
		totalProduct *= steps
	}
	return totalProduct
}

func main() {
	absPathName, _ := filepath.Abs("src/day10/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getMinimumInstructionsProduct(output))
	fmt.Println(getMinimumInstructionsForAllProduct(output))
}

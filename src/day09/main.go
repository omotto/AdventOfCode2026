package main

import (
	"advent2026/pkg/file"
	"fmt"
	"log/slog"
	"path/filepath"
)

const (
	Up = iota
	Down
	Left
	Right
)

func getGrid(s []string) [][]byte {
	var grid [][]byte
	for _, line := range s {
		if len(line) > 0 {
			grid = append(grid, []byte(line))
		}
	}
	return grid
}

func calcPrintTime(grid [][]byte) int {
	totalTime := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[0]); x++ {
			baseTime := 0
			switch grid[y][x] {
			case '|':
				baseTime = 2
			case '-':
				baseTime = 3
			case 'F':
				baseTime = 5
			case '7':
				baseTime = 7
			case 'L':
				baseTime = 11
			case 'J':
				baseTime = 13
			}
			if baseTime > 0 {
				factor := 1 + y + 1000*x
				totalTime += baseTime * factor
			}
		}
	}
	return totalTime
}

func getFilledGrid(grid [][]byte) [][]byte {
	// movements
	dY := [4]int{-1, 1, 0, 0}
	dX := [4]int{0, 0, -1, 1}
	directions := [4]int{Down, Up, Left, Right}
	// loop updating board until no updates are possible
	isBoardChanged := true
	for isBoardChanged {
		isBoardChanged = false
		for y := 0; y < len(grid); y++ {
			for x := 0; x < len(grid[0]); x++ {
				if grid[y][x] != '.' {
					continue
				}
				mustMask := 0
				mustCount := 0
				possibleMask := 0
				possibleCount := 0
				// Check neighbors from four directions from current tile
				for _, dir := range directions {
					yy, xx := y+dY[dir], x+dX[dir]
					// Check if we're out ot bounds
					if yy < 0 || yy >= len(grid) || xx < 0 || xx >= len(grid[0]) || grid[yy][xx] == '#' {
						continue
					}
					neighbor := grid[yy][xx]
					if neighbor == '.' {
						possibleMask |= 1 << dir
						possibleCount++
					} else if neighbor == '|' && (dir == Up || dir == Down) ||
						neighbor == '-' && (dir == Left || dir == Right) ||
						neighbor == 'F' && (dir == Up || dir == Left) ||
						neighbor == '7' && (dir == Up || dir == Right) ||
						neighbor == 'L' && (dir == Down || dir == Left) ||
						neighbor == 'J' && (dir == Down || dir == Right) {
						// Vecino conocido apunta hacia aquí -> conexión obligatoria
						mustMask |= 1 << dir
						mustCount++
						possibleMask |= 1 << dir
						possibleCount++
					}
				}
				if mustCount == 2 {
					switch mustMask {
					case (1 << Up) | (1 << Down):
						grid[y][x] = '|'
					case (1 << Left) | (1 << Right):
						grid[y][x] = '-'
					case (1 << Down) | (1 << Right):
						grid[y][x] = 'F'
					case (1 << Down) | (1 << Left):
						grid[y][x] = '7'
					case (1 << Up) | (1 << Right):
						grid[y][x] = 'L'
					case (1 << Up) | (1 << Left):
						grid[y][x] = 'J'
					default:
						grid[y][x] = '.'
					}
					isBoardChanged = true
				} else if possibleCount == 2 {
					switch possibleMask {
					case (1 << Up) | (1 << Down):
						grid[y][x] = '|'
					case (1 << Left) | (1 << Right):
						grid[y][x] = '-'
					case (1 << Down) | (1 << Right):
						grid[y][x] = 'F'
					case (1 << Down) | (1 << Left):
						grid[y][x] = '7'
					case (1 << Up) | (1 << Right):
						grid[y][x] = 'L'
					case (1 << Up) | (1 << Left):
						grid[y][x] = 'J'
					default:
						grid[y][x] = '.'
					}
					isBoardChanged = true
				}
			}
		}
	}
	return grid
}

func getPrintTime(s []string) int {
	grid := getGrid(s)
	grid = getFilledGrid(grid)
	return calcPrintTime(grid)
}

// --

// copyGrid Create an exact copy of incoming grid
func copyGrid(g [][]byte) [][]byte {
	cp := make([][]byte, len(g))
	for y, _ := range g {
		cp[y] = make([]byte, len(g[y]))
		copy(cp[y], g[y])
	}
	return cp
}

// isValidPlacement Check if current tile is compatible with its 4 neighbors
func isValidPlacement(grid [][]byte, y, x int, tile byte) bool {
	maxY, maxX := len(grid), len(grid[0])
	dY := [4]int{-1, 1, 0, 0}
	dX := [4]int{0, 0, -1, 1}
	directions := [4]int{Down, Up, Left, Right}
	for _, dir := range directions {
		wantConn := false
		switch tile {
		case '|':
			wantConn = dir == Up || dir == Down
		case '-':
			wantConn = dir == Left || dir == Right
		case 'F':
			wantConn = dir == Down || dir == Right
		case '7':
			wantConn = dir == Down || dir == Left
		case 'L':
			wantConn = dir == Up || dir == Right
		case 'J':
			wantConn = dir == Up || dir == Left
		}
		yy, xx := y+dY[dir], x+dX[dir]
		if yy < 0 || yy >= maxY || xx < 0 || xx >= maxX || grid[yy][xx] == '#' {
			if wantConn {
				return false
			}
			continue
		}
		neighbor := grid[yy][xx]
		if neighbor != '.' {
			neighborConn := false
			switch neighbor {
			case '|':
				neighborConn = dir == Up || dir == Down
			case '-':
				neighborConn = dir == Left || dir == Right
			case 'F':
				neighborConn = dir == Up || dir == Left
			case '7':
				neighborConn = dir == Up || dir == Right
			case 'L':
				neighborConn = dir == Down || dir == Left
			case 'J':
				neighborConn = dir == Down || dir == Right
			}
			if wantConn != neighborConn {
				return false
			}
		}
	}
	return true
}

// hasValidLoops Check there is no smaller closed loops than totalTiles (we should use all of them)
func hasValidLoops(grid [][]byte, totalTiles int) bool {
	maxY, maxX := len(grid), len(grid[0])
	// visited table
	visited := make([][]bool, maxY)
	for i := range visited {
		visited[i] = make([]bool, maxX)
	}
	// movements
	dY := [4]int{-1, 1, 0, 0}
	dX := [4]int{0, 0, -1, 1}
	directions := [4]int{Down, Up, Left, Right}
	// --
	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if grid[y][x] == '#' || grid[y][x] == '.' || visited[y][x] {
				continue
			}
			// Check all connections through (BFS/DFS) ot ocunt its nodes and check if there are any open node to '.'
			queue := [][2]int{{y, x}}
			visited[y][x] = true
			count := 0
			hasOpenEnd := false
			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				count++
				yy, xx := curr[0], curr[1]
				tile := grid[yy][xx]
				for _, dir := range directions {
					connects := false
					switch tile {
					case '|':
						connects = dir == Up || dir == Down
					case '-':
						connects = dir == Left || dir == Right
					case 'F':
						connects = dir == Down || dir == Right
					case '7':
						connects = dir == Down || dir == Left
					case 'L':
						connects = dir == Up || dir == Right
					case 'J':
						connects = dir == Up || dir == Left
					}
					if !connects {
						continue
					}
					newY, newX := yy+dY[dir], xx+dX[dir]
					if newY < 0 || newY >= maxY || newX < 0 || newX >= maxX || grid[newY][newX] == '#' {
						return false // out of boundaries
					}
					if grid[newY][newX] == '.' {
						hasOpenEnd = true // open node
					} else if !visited[newY][newX] {
						visited[newY][newX] = true
						queue = append(queue, [2]int{newY, newX})
					}
				}
			}
			// If there are no open nodes, means we have closed loop, then check if it isn't less than all available spaces in the board
			if !hasOpenEnd && count < totalTiles {
				return false
			}
		}
	}
	return true
}

func solve(grid [][]byte, totalTiles int) ([][]byte, bool) {
	grid = getFilledGrid(grid)
	if !hasValidLoops(grid, totalTiles) {
		return nil, false
	}
	maxY, maxX := len(grid), len(grid[0])
	bestY, bestX := -1, -1
	var bestOptions []byte
	// Lookk for the '.' tile with less valid options (heurístic MRV)
	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if grid[y][x] == '.' {
				var opts []byte
				for _, tile := range []byte{'|', '-', 'F', '7', 'L', 'J'} {
					if isValidPlacement(grid, y, x, tile) {
						opts = append(opts, tile)
					}
				}
				if len(opts) == 0 {
					return nil, false // if there is no option, means not possible to solve
				}
				if bestY == -1 || len(opts) < len(bestOptions) {
					bestY, bestX = y, x
					bestOptions = opts
				}
			}
		}
	}
	// if there are no more '.' we filled all the board
	if bestY == -1 {
		return grid, true
	}
	// Recursive
	for _, opt := range bestOptions {
		nextGrid := copyGrid(grid)
		nextGrid[bestY][bestX] = opt
		if res, ok := solve(nextGrid, totalTiles); ok {
			return res, true
		}
	}
	return nil, false
}

func getPrintTime2(s []string) int {
	grid := getGrid(s)
	// Count how many tiles we need to generate the circuit (all of them, less '#')
	totalTiles := 0
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '#' {
				totalTiles++
			}
		}
	}
	solvedGrid, ok := solve(grid, totalTiles)
	if !ok {
		slog.Error("No solution found.")
		return 0
	}
	return calcPrintTime(solvedGrid)
}

func main() {
	absPathName, _ := filepath.Abs("src/day09/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getPrintTime(output))
	fmt.Println(getPrintTime2(output))
}

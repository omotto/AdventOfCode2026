package main

import (
	"advent2026/pkg/file"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
)

type coord struct {
	X, Y int
}

func getGraph(s []string) map[string]map[string]struct{} {
	graph := make(map[string]map[string]struct{})
	for _, l := range s {
		parts := strings.Split(strings.TrimSpace(l), "-") // from each line gets the node
		node := parts[0]
		neighbors := strings.Split(parts[1], ",")
		for _, neighbor := range neighbors { // create node - neighbours connections and vice-versa
			if _, ok := graph[node]; !ok {
				graph[node] = make(map[string]struct{})
			}
			if _, ok := graph[neighbor]; !ok {
				graph[neighbor] = make(map[string]struct{})
			}
			graph[node][neighbor] = struct{}{}
			graph[neighbor][node] = struct{}{}
		}
	}
	return graph
}

func getCornerNodes(graph map[string]map[string]struct{}) []string {
	var corners []string
	for node, neighbours := range graph {
		if len(neighbours) == 2 {
			corners = append(corners, node)
		}
	}
	return corners
}

func getRelativeMap(graph map[string]map[string]struct{}) map[string]coord {
	L := int(math.Sqrt(float64(len(graph)))) // side distance
	corners := getCornerNodes(graph)
	firstCorner := corners[0]
	distancesFromFirstCorner := getNodeDistancesFrom(graph, firstCorner)
	// search adjacent corner (Not diagonal one)
	var secondCorner string
	for _, corner := range corners {
		if distancesFromFirstCorner[corner] == L-1 {
			secondCorner = corner
			break
		}
	}
	distancesFromSecondCorner := getNodeDistancesFrom(graph, secondCorner)
	coords := make(map[string]coord, len(graph))
	for node := range graph {
		d0 := distancesFromFirstCorner[node]
		d1 := distancesFromSecondCorner[node]
		u := (d0 - d1 + (L - 1)) / 2
		v := d0 - u
		coords[node] = coord{u, v}
	}
	return coords
}

func getNodeDistancesFrom(graph map[string]map[string]struct{}, referenceNode string) map[string]int {
	distances := map[string]int{referenceNode: 0} // node -> distance from reference node
	queue := []string{referenceNode}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for neighbour := range graph[node] {
			if _, ok := distances[neighbour]; !ok {
				distances[neighbour] = distances[node] + 1
				queue = append(queue, neighbour)
			}
		}
	}
	return distances
}

func getCenterNumber(s []string) int {
	var middleNode int
	graph := getGraph(s)
	coordGraph := getRelativeMap(graph)
	L := int(math.Sqrt(float64(len(graph))))
	for node, c := range coordGraph {
		if c.X == L/2 && c.Y == L/2 {
			middleNode, _ = strconv.Atoi(node)
			break
		}
	}
	return middleNode
}

func solveMatrix(rel map[string]coord, anchors map[string]coord, goalNode string) coord {
	du2 := rel["2"].X - rel["1"].X
	dv2 := rel["2"].Y - rel["1"].Y
	du3 := rel["3"].X - rel["1"].X
	dv3 := rel["3"].Y - rel["1"].Y
	dx2 := anchors["2"].X - anchors["1"].X
	dy2 := anchors["2"].Y - anchors["1"].Y
	dx3 := anchors["3"].X - anchors["1"].X
	dy3 := anchors["3"].Y - anchors["1"].Y

	det := du2*dv3 - du3*dv2

	// M = Q * P^-1
	a := (dx2*dv3 - dx3*dv2) / det
	b := (-dx2*du3 + dx3*du2) / det
	c := (dy2*dv3 - dy3*dv2) / det
	d := (-dy2*du3 + dy3*du2) / det

	duObj := rel[goalNode].X - rel["1"].X
	dvObj := rel[goalNode].Y - rel["1"].Y

	xReal := a*duObj + b*dvObj + anchors["1"].X
	yReal := c*duObj + d*dvObj + anchors["1"].Y

	return coord{xReal, yReal}
}

func getCoordinates(s []string, anchors map[string]coord, goalNode string) coord {
	graph := getGraph(s)
	coordGraph := getRelativeMap(graph)
	return solveMatrix(coordGraph, anchors, goalNode)
}

func main() {
	absPathName, _ := filepath.Abs("src/day06/input.txt")
	output, _ := file.ReadInput(absPathName)

	fmt.Println(getCenterNumber(output))
	fmt.Println(getCoordinates(output, map[string]coord{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}, "2026"))
}

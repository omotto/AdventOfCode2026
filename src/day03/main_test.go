package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetSquares(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "This map contains 30 squares.",
			inputList: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####"},
			expectedVal: 30,
		},
		{
			desc: "This map contains 5 squares (four small and one large).",
			inputList: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#"},
			expectedVal: 5,
		},
		{
			desc: "This map contains two squares.",
			inputList: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##."},
			expectedVal: 2,
		},
		{
			desc: "This map contains two squares.",
			inputList: []string{
				"#..#",
				".##.",
				".##.",
				"#..#"},
			expectedVal: 2,
		},
		{
			desc: "This map contains two squares.",
			inputList: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#"},
			expectedVal: 2,
		},
		{
			desc: "This map contains two squares.",
			inputList: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#"},
			expectedVal: 2,
		},
		{
			desc: "This small map contains one square",
			inputList: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#"},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square",
			inputList: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#"},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square",
			inputList: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				"....."},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square",
			inputList: []string{
				".....",
				".....",
				".##..",
				".##..",
				"....."},
			expectedVal: 1,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getSquares(tc.inputList, isSquare)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetAngledSquares(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "This map contains 196 squares.",
			inputList: []string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######"},
			expectedVal: 196,
		},
		{
			desc: "This map contains 5 squares.",
			inputList: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#"},
			expectedVal: 5,
		},
		{
			desc: "This map contains 6 squares (four small squares, a medium square, and a large square).",
			inputList: []string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#.."},
			expectedVal: 6,
		},
		{
			desc: "This map contains 6 squares (four small squares, a medium square, and a large square).",
			inputList: []string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#"},
			expectedVal: 6,
		},
		{
			desc: "This small map contains one square.",
			inputList: []string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#...."},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square.",
			inputList: []string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#...."},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square.",
			inputList: []string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#."},
			expectedVal: 1,
		},
		{
			desc: "This small map contains one square.",
			inputList: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#"},
			expectedVal: 1,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getSquares(tc.inputList, isAngledSquares)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetMinimumInstructionsProduct(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In this example, this product is 28 * 36 * 48 = 48384.",
			inputList: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
				"",
				"#########################",
				"#@..#.#@....#@..#.#@....#",
				"#.###.#.#####.#.#.#####.#",
				"#.....#.#...#.#.#.#.#...#",
				"#####.#.#.###.###.#.#.###",
				"#....S#....S#....S#....S#",
				"#########################",
				"",
				"#########################",
				"#@..#...#@....#.#@......#",
				"#.#.#.#.#.#####.#.#.#####",
				"#.#...#.#.#.....#.#.....#",
				"#.#######.#.###.#.#####.#",
				"#...#...#.#...#.#.#...#.#",
				"#.#.#.###.###.#.#.###.#.#",
				"#.#....S#.....#S#...#..S#",
				"#########################"},
			expectedVal: 48384,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMinimumInstructionsProduct(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetMinimumInstructionsForAllProduct(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In this example, the fewest instructions required to place all four robots in shelters in each region is 21 * 16 * 34.",
			inputList: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
				"",
				"#########################",
				"#@..#.#@....#@..#.#@....#",
				"#.###.#.#####.#.#.#####.#",
				"#.....#.#...#.#.#.#.#...#",
				"#####.#.#.###.###.#.#.###",
				"#....S#....S#....S#....S#",
				"#########################",
				"",
				"#########################",
				"#@..#...#@....#.#@......#",
				"#.#.#.#.#.#####.#.#.#####",
				"#.#...#.#.#.....#.#.....#",
				"#.#######.#.###.#.#####.#",
				"#...#...#.#...#.#.#...#.#",
				"#.#.#.###.###.#.#.###.#.#",
				"#.#....S#.....#S#...#..S#",
				"#########################"},
			expectedVal: 21 * 16 * 34,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMinimumInstructionsForAllProduct(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

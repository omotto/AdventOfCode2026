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

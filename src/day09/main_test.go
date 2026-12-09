package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetPrintTime(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "This tiny mainboard would take 50104 microseconds to print.",
			inputList: []string{
				"F-7",
				"|#|",
				"L-J"},
			expectedVal: 50104,
		},
		{
			desc: "In the above example, counting the undamaged traces and the traces that you can deduce must be a specific shape, the total print time would be 290521 microseconds.",
			inputList: []string{
				"...#..",
				"......",
				"F...F.",
				"L..7..",
				"......",
				"...#.."},
			expectedVal: 290521,
		},
		{
			desc: "After deducing the shapes of as many traces as possible, this resulting mainboard would take 1853455 microseconds to print.",
			inputList: []string{
				"..........",
				".|.F..|...",
				"..|....-..",
				"...L.F-..J",
				"L...#...-.",
				".....-...|",
				"..7#L..|..",
				"|.........",
				"..||..-.-.",
				".........."},
			expectedVal: 1853455,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getPrintTime(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetPrintTime2(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "Printing the above mainboard would take 662985 microseconds.",
			inputList: []string{
				"...#..",  // F-7#F7
				"......",  // L7|FJ|
				"F...F.",  // FJLJFJ
				"L..7..",  // L7F7L7
				"......",  // FJ|L7|
				"...#.."}, // L-J#LJ
			expectedVal: 662985,
		},
		{
			desc: "This larger mainboard would take 2663193 microseconds to print.",
			inputList: []string{
				"..........",  // F7F-7F7F-7
				".|.F..|...",  // |||FJ||L7|
				"..|....-..",  // ||||FJL-J|
				"...L.F-..J",  // |LJLJF---J
				"L...#...-.",  // L--7#L---7
				".....-...|",  // F--JF-7F7|
				"..7#L..|..",  // |F7#L7||||
				"|.........",  // |||F7|LJLJ
				"..||..-.-.",  // |||||L---7
				".........."}, // LJLJL----J
			expectedVal: 2663193,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getPrintTime2(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

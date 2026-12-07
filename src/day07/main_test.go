package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetCoordinates(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal coord
	}{
		{
			desc: "in this example, the SHOVEL is at 10185,13797.",
			inputList: []string{
				"A is at 10606,13707",
				"B is +17,-161 from A",
				"C is -91,+60 from D",
				"E is at 10379,13888",
				"G is +0,-0 from H",
				"SHOVEL is between F and C",
				"F is at 9960,13817",
				"D is between E and B"},
			expectedVal: coord{10185, 13797},
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getCoordinates(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

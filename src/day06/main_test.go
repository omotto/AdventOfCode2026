package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetCenterNumber(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In the above example, the ID of the light in the middle of the grid is 6.",
			inputList: []string{
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3"},
			expectedVal: 6,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getCenterNumber(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetCoordinates(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal coord
	}{
		{
			desc: "In the above example, if you were to instead place the light with ID 1 at 11,20, place the light with ID 2 at 10,22, and place the light with ID 3 at 12,20, then the light with ID 7 would end up at coordinates 12,22.",
			inputList: []string{
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3"},
			expectedVal: coord{12, 22},
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getCoordinates(tc.inputList, map[string]coord{
				"1": {11, 20},
				"2": {10, 22},
				"3": {12, 20},
			}, "7")
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff X %s", diff)
			}
		})
	}
}

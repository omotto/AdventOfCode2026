package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetMultThreeMostCommonNumber(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In this list, the three most common IDs are 76, 57, and 43. Surely, these are the IDs for the gizmos, contraptions, and apparatuses! (Multiplying these IDs together gives 186276.)",
			inputList: []string{
				"57",
				"57",
				"55",
				"57",
				"76",
				"78",
				"57",
				"45",
				"43",
				"78",
				"43",
				"76",
				"43",
				"78",
				"57",
				"45",
				"57",
				"76",
				"43",
				"43",
				"76",
			},
			expectedVal: 186276,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMultThreeMostCommonNumber(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGeMultThreeLessCommonNumber(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In the example list above, the three least common IDs are 45, 78, and 55; these multiply together to produce 193050.",
			inputList: []string{
				"57",
				"57",
				"55",
				"57",
				"76",
				"78",
				"57",
				"45",
				"43",
				"78",
				"43",
				"76",
				"43",
				"78",
				"57",
				"45",
				"57",
				"76",
				"43",
				"43",
				"76",
			},
			expectedVal: 193050,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMultThreeLessCommonNumber(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

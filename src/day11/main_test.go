package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetIDLocation(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In the above example, running the logistics software on item number 2026 produces a location ID of 3545.",
			inputList: []string{
				"acc = acc + 48 if acc < 460",
				"acc = 1538 - acc",
				"acc = 2109 - acc if acc > 1055",
				"acc = acc + 513",
				"acc = acc + -8 if acc > 1554",
				"acc = 3937 - acc",
				"acc = 4773 - acc if acc > 2385",
				"acc = acc + 1 if acc > 2380",
				"acc = 4765 - acc if acc < 2382",
				"acc = acc + -1 if acc < 2384",
				"acc = 4769 - acc if acc < 2385",
				"acc = acc + -359"},
			expectedVal: 3545,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getIDLocation(tc.inputList, 2026)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestCountInitialIDs(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In the above example, there are exactly 40 location IDs which produce item number 2026.",
			inputList: []string{
				"acc = acc + 48 if acc < 460",
				"acc = 1538 - acc",
				"acc = 2109 - acc if acc > 1055",
				"acc = acc + 513",
				"acc = acc + -8 if acc > 1554",
				"acc = 3937 - acc",
				"acc = 4773 - acc if acc > 2385",
				"acc = acc + 1 if acc > 2380",
				"acc = 4765 - acc if acc < 2382",
				"acc = acc + -1 if acc < 2384",
				"acc = 4769 - acc if acc < 2385",
				"acc = acc + -359"},
			expectedVal: 40,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := countInitialIDs(tc.inputList, 2026)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

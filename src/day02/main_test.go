package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetDistance(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "A robot with program roygbv would travel a total distance of 11.",
			inputList:   []string{"roygbv"},
			expectedVal: 11,
		},
		{
			desc:        "A robot with program vbgyor would travel a total distance of 30.",
			inputList:   []string{"vbgyor"},
			expectedVal: 30,
		},
		{
			desc:        "A robot with program vvvvvv would travel a total distance of 35.",
			inputList:   []string{"vvvvvv"},
			expectedVal: 35,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getDistance(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetMaxDistance(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.",
			inputList:   []string{"rvvvbg"},
			expectedVal: 33,
		},
		{
			desc:        "The program groovyyoyo could be rearranged for a total distance of 55.",
			inputList:   []string{"groovyyoyo"},
			expectedVal: 55,
		},
		{
			desc:        "The program roygbvroygbvroygbv could be rearranged for a total distance of 103.",
			inputList:   []string{"roygbvroygbvroygbv"},
			expectedVal: 103,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMaxDistance(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetMaxDistance2(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.",
			inputList:   []string{"rvvvbg"},
			expectedVal: 33,
		},
		{
			desc:        "The program groovyyoyo could be rearranged for a total distance of 55.",
			inputList:   []string{"groovyyoyo"},
			expectedVal: 55,
		},
		{
			desc:        "The program roygbvroygbvroygbv could be rearranged for a total distance of 103.",
			inputList:   []string{"roygbvroygbvroygbv"},
			expectedVal: 103,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMaxDistance2(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetMaxDistance3(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.",
			inputList:   []string{"rvvvbg"},
			expectedVal: 33,
		},
		{
			desc:        "The program groovyyoyo could be rearranged for a total distance of 55.",
			inputList:   []string{"groovyyoyo"},
			expectedVal: 55,
		},
		{
			desc:        "The program roygbvroygbvroygbv could be rearranged for a total distance of 103.",
			inputList:   []string{"roygbvroygbvroygbv"},
			expectedVal: 103,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getMaxDistance3(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

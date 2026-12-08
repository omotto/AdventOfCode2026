package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetPassword(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal string
	}{
		{
			desc: "in this example, the password is dceacbed.",
			inputList: []string{
				"Seed: abcde",
				"Password start: 60",
				"Password length: 8"},
			expectedVal: "dceacbed",
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getPassword(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetPassword2(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal string
	}{
		{
			desc: "The actual password start value you would need to use in this example is 100000000000060. After running the string extension algorithm a bit longer, you can find the correct password in the extended string by looking at the 8 letters starting with the 100000000000060th letter: edebcaac.",
			inputList: []string{
				"Seed: abcde",
				"Password start: 60",
				"Password length: 8"},
			expectedVal: "edebcaac",
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getPassword2(tc.inputList, 100000000000000)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

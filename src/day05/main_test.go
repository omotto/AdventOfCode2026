package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetSumButtons(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "For example, suppose the fancy microwave had these buttons: [9] [*9] [/2] [1->9] [oct] [bksp] the sum of all of these numbers (counting each distinct number only once) is 4268.",
			inputList:   []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"},
			expectedVal: 4268,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getSumButtons(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetSumButtonsRecursive(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "For example, suppose the fancy microwave had these buttons: [9] [*9] [/2] [1->9] [oct] [bksp] the sum of all of these numbers (counting each distinct number only once) is 4268.",
			inputList:   []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"},
			expectedVal: 4268,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getSumButtonsRecursive(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetSumButtons2(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "Consider [9] [*9] [/2] [1->9] [oct] [bksp]. Starting from 0, you could obtain many different numbers with any number of button presses. The sum of every distinct number you could obtain is 35332647.",
			inputList:   []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"},
			expectedVal: 35332647,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getSumButtons2(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

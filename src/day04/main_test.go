package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetTotalNumberInstructions(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc:        "The barcode o??v???y requires a minimum of five instructions to reproduce.",
			inputList:   []string{"o??v???y"},
			expectedVal: 5,
		},
		{
			desc:        "The barcode ??bg?v?? requires a minimum of four instructions.",
			inputList:   []string{"??bg?v??"},
			expectedVal: 4,
		},
		{
			desc:        "The barcode ??b????? requires a minimum of one instruction.",
			inputList:   []string{"??b?????"},
			expectedVal: 1,
		},
		{
			desc:        "The fully-illegible barcode ??? can be replaced by sending the printer any instructions, so the minimum number of required instructions is one.",
			inputList:   []string{"???"},
			expectedVal: 1,
		},
		{
			desc:        "The fewest instructions you could give the barcode printer to produce rgbrgbrgbr is 3.",
			inputList:   []string{"rgbrgbrgbr"},
			expectedVal: 3,
		},
		{
			desc:        "The instructions vr would cost only 2 .",
			inputList:   []string{"?rv"},
			expectedVal: 2,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getTotalNumberInstructions(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

func TestGetTotalNumberInstructions2(t *testing.T) {
	tcs := []struct {
		desc        string
		inputList   []string
		expectedVal int
	}{
		{
			desc: "In this example, this requires a minimum of 16 instructions.",
			inputList: []string{
				"rro??",
				"?g",
				"?g???",
				"??r?????",
				"??g?",
				"??",
				"yy?v?o",
				"???v",
				"b?g??",
				"?y??v?or",
				"????r?o",
				"??",
				"?????",
				"?r??v?r"},
			expectedVal: 16,
		},
	}
	for _, tc := range tcs {
		t.Run(tc.desc, func(t *testing.T) {
			got := getTotalNumberInstructions2(tc.inputList)
			if diff := cmp.Diff(tc.expectedVal, got); diff != "" {
				t.Errorf("sum has diff %s", diff)
			}
		})
	}
}

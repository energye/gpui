//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "testing"

// styletruth argument-validation error paths (no node execution).
func TestStyleTruth_ArgErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"empty", nil},
		{"unknown_flag", []string{"--bogus"}},
		{"component_missing_value", []string{"--component"}},
		{"theme_missing_value", []string{"--component", "divider", "--theme"}},
		{"out_missing_value", []string{"--tokens", "--out"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if code := cmdStyleTruth(tc.args); code != 2 {
				t.Fatalf("cmdStyleTruth(%v) = %d, want 2", tc.args, code)
			}
		})
	}
}
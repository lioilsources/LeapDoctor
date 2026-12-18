package main

import "testing"

// TestClampLinesRejectsInjection verifies that caller-supplied `lines` values
// are reduced to a bounded integer before they reach the `bash -c … head -%d`
// command in SelinuxStatus. Shell metacharacters must never survive.
func TestClampLinesRejectsInjection(t *testing.T) {
	cases := map[string]int{
		"":                  20, // default
		"50":                50,
		"  30  ":            30, // trimmed
		"-5":                20, // non-positive → default
		"0":                 20, // non-positive → default
		"abc":               20, // non-numeric → default
		"20; touch /tmp/pwn": 20, // injection attempt → default (no metachars survive)
		"1; id > /tmp/who":   20, // injection attempt → default
		"99999":             maxDenialLines, // clamped
	}
	for in, want := range cases {
		if got := clampLines(in); got != want {
			t.Errorf("clampLines(%q) = %d, want %d", in, got, want)
		}
	}
}

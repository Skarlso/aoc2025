package main

import "testing"

func TestLargestTwelveDigitNumberWithBacktracking(t *testing.T) {
	n := "818181911112111"
	res := largestTwelveDigitNumber(n)
	expect := 888911112111
	if res != expect {
		t.Fatalf("For input %s, expected %d but got %d", n, expect, res)
	}
}

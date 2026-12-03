package main

import "testing"

func TestSum(t *testing.T) {
	got := Sum(3, 2, 3, 4)
	want := 12

	if got != want {
		t.Errorf("Sum(3,2,3,4) = %d, i want %d", got, want)
	}
}

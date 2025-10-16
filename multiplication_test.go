package main

import "testing"

func TestMultiply(t *testing.T) {
	result := Multiply(3, 4)
	if result != 12 {
		t.Errorf("Expected result to be 12, but got %d", result)
	}
}

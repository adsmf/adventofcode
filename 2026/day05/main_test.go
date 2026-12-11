package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	// Part 1: 24359
	// Part 2: 37891524
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

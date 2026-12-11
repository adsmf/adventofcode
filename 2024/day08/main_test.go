package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	// Part 1: 357
	// Part 2: 1266
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

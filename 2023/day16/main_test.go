package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	// Part 1: 7477
	// Part 2: 7853
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 6494
	//Part 2: 2691
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

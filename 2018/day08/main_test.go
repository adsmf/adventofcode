package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 43996
	//Part 2: 35189
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

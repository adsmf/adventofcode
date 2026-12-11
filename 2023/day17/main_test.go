package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 694
	//Part 2: 829
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

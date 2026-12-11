package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 55172
	//Part 2: 54925
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

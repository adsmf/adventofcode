package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 283
	//Part 2: 195
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

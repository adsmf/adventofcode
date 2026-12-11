package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 118
	//Part 2: 143153
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

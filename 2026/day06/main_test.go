package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 600
	//Part 2: 44,52
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 6775
	//Part 2: 3356
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

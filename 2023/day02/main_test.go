package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 2204
	//Part 2: 71036
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

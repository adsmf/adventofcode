package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 948
	//Part 2: 10695960
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

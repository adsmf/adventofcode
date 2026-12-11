package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 99460
	//Part 2: 500
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

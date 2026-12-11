package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1986
	//Part 2: 2464
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

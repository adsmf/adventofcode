package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 68775
	//Part 2: 202585
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

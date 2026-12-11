package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 445
	//Part 2: 13225
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 407
	//Part 2: 459
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

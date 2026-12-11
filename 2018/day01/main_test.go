package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 490
	//Part 2: 70357
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

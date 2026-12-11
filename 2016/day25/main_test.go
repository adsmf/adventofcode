package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 175
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

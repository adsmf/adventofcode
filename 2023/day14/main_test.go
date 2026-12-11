package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 108144
	//Part 2: 108404
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

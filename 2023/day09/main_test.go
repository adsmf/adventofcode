package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1681758908
	//Part 2: 803
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

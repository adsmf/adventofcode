package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 251
	//Part 2: 758
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

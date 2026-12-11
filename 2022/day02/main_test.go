package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 11767
	//Part 2: 13886
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

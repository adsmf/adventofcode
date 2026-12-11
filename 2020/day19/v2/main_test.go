package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 111
	//Part 2: 343
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

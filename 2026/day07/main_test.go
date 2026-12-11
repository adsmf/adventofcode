package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 17193,13857
	//Part 2: 10066,19624
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

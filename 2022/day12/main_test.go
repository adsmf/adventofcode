package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 391
	//Part 2: 386
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

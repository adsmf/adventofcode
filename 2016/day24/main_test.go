package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 500
	//Part 2: 748
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

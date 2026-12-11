package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 567
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

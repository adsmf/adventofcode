package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1466
	//Part 2: 8250
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

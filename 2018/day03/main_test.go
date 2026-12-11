package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 120419
	//Part 2: 445
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

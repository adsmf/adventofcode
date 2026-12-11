package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 993
	//Part 2: 1849
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

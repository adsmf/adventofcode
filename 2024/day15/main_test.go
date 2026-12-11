package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1398947
	//Part 2: 1397393
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

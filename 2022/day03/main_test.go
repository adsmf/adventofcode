package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 8088
	//Part 2: 2522
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

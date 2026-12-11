package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1422
	//Part 2: 1009299
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

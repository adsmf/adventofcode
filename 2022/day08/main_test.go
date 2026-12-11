package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1672
	//Part 2: 327180
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

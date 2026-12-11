package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 376777
	//Part 2: 3903937
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

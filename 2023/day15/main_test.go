package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 514281
	//Part 2: 244199
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

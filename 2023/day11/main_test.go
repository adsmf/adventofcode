package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 9647174
	//Part 2: 377318892554
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

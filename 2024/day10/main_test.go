package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 667
	//Part 2: 1344
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

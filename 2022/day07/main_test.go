package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1391690
	//Part 2: 5469168
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

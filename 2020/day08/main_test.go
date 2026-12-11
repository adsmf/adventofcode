package main

import "testing"

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1501
	//Part 2: 509
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

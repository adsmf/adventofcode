package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 7647170
	//Part 2: 210288458120528
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

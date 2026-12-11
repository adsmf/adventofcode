package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 530
	//Part 2: 93292
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

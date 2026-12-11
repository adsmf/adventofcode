package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 832
	//Part 2: 517
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkBitwise(b *testing.B) {
	for b.Loop() {
		loadBitwise("input.txt")
	}
}

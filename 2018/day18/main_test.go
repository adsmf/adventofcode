package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 675100
	//Part 2: 191820
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		lumberLife(10)
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		lumberLife(1000000000)
	}
}

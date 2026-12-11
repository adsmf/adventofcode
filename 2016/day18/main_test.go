package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1951
	//Part 2: 20002936
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	traps := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		countSafe(traps, 40)
	}
}

func BenchmarkPart2(b *testing.B) {
	traps := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		countSafe(traps, 400000)
	}
}

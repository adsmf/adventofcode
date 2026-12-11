package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1834471
	//Part 2: 1420064
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		part2(input)
	}
}

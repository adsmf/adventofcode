package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 19449262
	//Part 2: 119
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		part1()
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		part2()
	}
}

package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 26937
	//Part 2: 4893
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

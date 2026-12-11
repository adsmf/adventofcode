package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 1016131
	//Part 2: 276432018
}

func BenchmarkMain(b *testing.B) {
	for b.Loop() {
		part1()
		part2()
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

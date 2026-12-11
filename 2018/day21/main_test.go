package main

import (
	"testing"
)

func ExampleMain() {
	test = true
	main()
	//Output:
	//Part 1: 13270004
	//Part 2: 12879142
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

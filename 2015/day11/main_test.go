package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: hxbxxyzz
	//Part 2: hxcaabcc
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

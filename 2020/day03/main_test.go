package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 262
	//Part 2: 2698900776
}

func BenchmarkMain(b *testing.B) {
	for b.Loop() {
		part1()
		part2()
	}
}

func BenchmarkPart1alt(b *testing.B) {
	for b.Loop() {
		part1()
	}
}

func BenchmarkPart2alt(b *testing.B) {
	for b.Loop() {
		part2()
	}
}

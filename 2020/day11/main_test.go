package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	// Part 1: 2281
	// Part 2: 2085
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	floorplan := load("input.txt")
	benchmark = true
	b.ResetTimer()
	for b.Loop() {
		seatLife(floorplan, false)
	}
}

func BenchmarkPart2(b *testing.B) {
	floorplan := load("input.txt")
	benchmark = true
	b.ResetTimer()
	for b.Loop() {
		seatLife(floorplan, true)
	}
}

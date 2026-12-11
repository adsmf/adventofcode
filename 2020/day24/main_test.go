package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 312
	//Part 2: 3733
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		layTiles("input.txt")
	}
}

func BenchmarkPart2(b *testing.B) {
	_, tiles := layTiles("input.txt")
	b.ResetTimer()
	for b.Loop() {
		tileLife(tiles, 100)
	}
}

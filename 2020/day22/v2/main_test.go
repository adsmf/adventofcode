package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 33434
	//Part 2: 31657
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

func BenchmarkHashSprint(b *testing.B) {
	hands := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		hands.hashSprint()
	}
}

func BenchmarkHashScore(b *testing.B) {
	hands := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		hands.hashScore()
	}
}

func BenchmarkHashByteSlice(b *testing.B) {
	hands := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		hands.hashFromByteSlice()
	}
}

func BenchmarkHashBuffer(b *testing.B) {
	hands := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		hands.hashByteBuffer()
	}
}

func BenchmarkHashCombine(b *testing.B) {
	hands := load("input.txt")
	b.ResetTimer()
	for b.Loop() {
		hands.hashCombine()
	}
}

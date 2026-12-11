package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 5108096
	//Part 2: 10553942650264
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		loadInput()
	}
}
func BenchmarkP1(b *testing.B) {
	g := loadInput()
	for b.Loop() {
		part1(g)
	}
}

func BenchmarkP2(b *testing.B) {
	g := loadInput()
	for b.Loop() {
		part2(g)
	}
}

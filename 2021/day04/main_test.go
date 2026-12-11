package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 39984
	//Part 2: 8468
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkMethods(b *testing.B) {
	b.Run("LoadInput", func(b *testing.B) {
		for b.Loop() {
			loadInput()
		}
	})
	draws, boards := loadInput()
	b.Run("GenerateWinSets", func(b *testing.B) {
		for b.Loop() {
			generateWinSets(draws, boards)
		}
	})
	b.Run("getScores", func(b *testing.B) {
		for b.Loop() {
			getScores(draws, boards)
		}
	})
}

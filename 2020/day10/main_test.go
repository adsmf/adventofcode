package main

import (
	"io/ioutil"
	"testing"

	"github.com/adsmf/adventofcode/utils"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 2590
	//Part 2: 226775649501184
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	inputBytes, _ := ioutil.ReadFile("input.txt")
	adapters := utils.GetInts(string(inputBytes))
	b.ResetTimer()
	for b.Loop() {
		part1(adapters)
	}
}

func BenchmarkPart2(b *testing.B) {
	inputBytes, _ := ioutil.ReadFile("input.txt")
	adapters := utils.GetInts(string(inputBytes))
	b.ResetTimer()
	for b.Loop() {
		part2(adapters)
	}
}

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Answer(t *testing.T) {
	assert.Equal(t, 15097178, part1())
}

func TestPart2Answer(t *testing.T) {
	assert.Equal(t, 1558663, part2())
}

func ExampleMain() {
	main()
	//Output:
	// Part 1: 15097178
	// Part 2: 1558663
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

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

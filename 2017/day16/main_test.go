package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: iabmedjhclofgknp
	//Part 2: oildcmfeajhbpngk
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkPart1(b *testing.B) {
	ops := choreograph("input.txt")
	b.ResetTimer()
	for b.Loop() {
		dance(ops, 1)
	}
}

func BenchmarkPart2(b *testing.B) {
	ops := choreograph("input.txt")
	b.ResetTimer()
	for b.Loop() {
		dance(ops, 1000000000)
	}
}

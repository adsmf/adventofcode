package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 5434
	//Part 2: agimdjvlhedpsyoqfzuknpjwt
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

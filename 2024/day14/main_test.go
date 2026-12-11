package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 230435667
	//Part 2: 7709
}
func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

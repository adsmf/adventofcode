package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: qvbdtwnjwqjdtwqv
	//Part 2: vbwtwnjvbdtqwnjv
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

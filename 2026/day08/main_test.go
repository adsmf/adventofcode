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
	for i := 0; i < b.N; i++ {
		main()
	}
}

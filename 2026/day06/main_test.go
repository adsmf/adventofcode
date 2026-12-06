package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 600
	//Part 2: 44,52
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for i := 0; i < b.N; i++ {
		main()
	}
}

package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: ZRLJGSCTR
	//Part 2: PRTTGRFPB
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

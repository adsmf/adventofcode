package main

import "testing"

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

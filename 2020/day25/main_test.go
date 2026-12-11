package main

import (
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 354320
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

func BenchmarkFindLoop(b *testing.B) {
	doorPublic := 19452773
	for b.Loop() {
		findLoop(doorPublic)
	}
}

func BenchmarkFindLoopBSGS(b *testing.B) {
	doorPublic := 19452773
	for b.Loop() {
		findLoopBSGS(doorPublic)
	}
}

func BenchmarkGenKey(b *testing.B) {
	cPub, dLoop := 12232269, 5882067
	for b.Loop() {
		genKey(cPub, dLoop)
	}
}

func BenchmarkGenKeyBig(b *testing.B) {
	cPub, dLoop := 12232269, 5882067
	for b.Loop() {
		genKeyBig(cPub, dLoop)
	}
}

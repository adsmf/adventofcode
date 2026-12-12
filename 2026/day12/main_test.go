package main

import (
	"os"
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 877580941424508
}

func TestExamples(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"example1.txt", 19472200},
	}
	for _, test := range tests {
		t.Run(test.file, func(t *testing.T) {
			raw, err := os.ReadFile(test.file)
			if err != nil {
				t.Fatal(err)
			}
			if got := solve(raw); got != test.want {
				t.Errorf("got %d, want %d", got, test.want)
			}
		})
	}
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for b.Loop() {
		main()
	}
}

package main

import (
	"fmt"
	"os"
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 7987168531
	//Part 2: 8759582636
}

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		file string
		want, want2 int
	}{
		{"example1.txt", 290521, 662985},
		{"example2.txt", 50104, 50104},
		{"example3.txt", 1853455, 2663193},
	}
	for id, test := range tests {
		t.Run(fmt.Sprintf("Part1-Test%d", id+1), func(t *testing.T) {
			raw, err := os.ReadFile(test.file)
			if err != nil {
				t.Fatal(err)
			}
			got, got2 := solve(raw)
			if got != test.want {
				t.Errorf("part 1: got %d, want %d", got, test.want)
			}
			if got2 != test.want2 {
				t.Errorf("part 2: got %d, want %d", got2, test.want2)
			}
		})
	}
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for i := 0; i < b.N; i++ {
		main()
	}
}

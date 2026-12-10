package main

import (
	"fmt"
	"os"
	"testing"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 36759011328
	//Part 2: 787802400
}

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		file        string
		want, want2 int
	}{
		{"example1.txt", 48384, 11424},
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

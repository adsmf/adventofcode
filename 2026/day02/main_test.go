package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 3645
	//Part 2: 5887
}

func TestExamples(t *testing.T) {
	tests := []struct {
		in     string
		p1, p2 int
	}{
		{"obbvb", 16, 0},
		{"roygbv", 11, 0},
		{"vbgyor", 30, 0},
		{"vvvvvv", 35, 0},
		{"vrvbvg", 0, 33},
		{"groovyyoyo", 0, 55},
		{"roygbvroygbvroygbv", 0, 103},
	}
	for _, test := range tests {
		t.Run(test.in, func(t *testing.T) {
			p1, p2 := solve([]byte(test.in))
			if test.p1 > 0 {
				require.Equal(t, test.p1, p1)
			}
			if test.p2 > 0 {
				require.Equal(t, test.p2, p2)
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

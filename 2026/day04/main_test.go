package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func ExampleMain() {
	main()
	//Output:
	//Part 1: 8117
	//Part 2: 1898
}

func TestAnswers(t *testing.T) {
}

func TestPart1Examples(t *testing.T) {
	type testDef struct {
		barcode string
		expect  int
	}
	tests := []testDef{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, test := range tests {
		t.Run(test.barcode, func(t *testing.T) {
			actual := minInstructions(remap(test.barcode))
			require.Equal(t, test.expect, actual)
			// Assertions here
		})
	}
}

func BenchmarkMain(b *testing.B) {
	benchmark = true
	for i := 0; i < b.N; i++ {
		main()
	}
}

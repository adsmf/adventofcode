package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input []byte

func main() {
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve(in []byte) (int, int) {
	p1 := 0
	combined := make([]byte, 0, len(in))
	start := 0
	for i := 0; i < len(in); i++ {
		ch := in[i]
		switch ch {
		case '\n':
			mi := minInstructions(combined[start:])
			p1 += mi
			start = len(combined)
		default:
			combined = append(combined, remap(ch))
		}
	}
	if start != len(combined) {
		mi := minInstructions(combined[start:])
		p1 += mi
	}
	return p1, minInstructions(combined)
}

func remap(ch byte) byte {
	//   slot: 7(?) 6(y) 5(v) 4(r) 3(o) 2(-) 1(g) 0(b)
	//   out:   3f   04   20   01   02   00   08   10
	return byte(uint64(0x3f04200102000810) >> ((ch & 0x1c) << 1))
}

func minInstructions(in []byte) int {
	for kInt := 1; kInt < len(in); kInt++ {
		if isValid(in, kInt) {
			return kInt
		}
	}
	return len(in)
}

func isValid(in []byte, interval int) bool {
	for start := 0; start < interval; start++ {
		ch := in[start]
		for i := start + interval; i < len(in); i += interval {
			chAt := in[i]
			if chAt&ch == 0 {
				return false
			}
			ch &= chAt
		}
	}
	return true
}

var benchmark = false

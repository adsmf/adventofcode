package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

func main() {
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve(in string) (int, int) {
	p1 := 0
	combined := strings.Builder{}
	utils.EachLine(in, func(index int, line string) (done bool) {
		line = remap(line)
		combined.WriteString(line)
		mi := minInstructions(line)
		p1 += mi
		return false
	})
	return p1, minInstructions(combined.String())
}

func remap(line string) string {
	return strings.Map(func(ch rune) rune {
		//   slot: 7(?) 6(y) 5(v) 4(r) 3(o) 2(-) 1(g) 0(b)
		//   out:   3f   04   20   01   02   00   08   10
		return rune(byte(uint64(0x3f04200102000810) >> ((ch & 0x1c) << 1)))
	}, line)
}

func minInstructions(in string) int {
	for kInt := 1; kInt < len(in); kInt++ {
		if isValid(in, kInt) {
			return kInt
		}
	}
	return len(in)
}

func isValid(in string, interval int) bool {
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

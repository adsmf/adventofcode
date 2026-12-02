package main

import (
	_ "embed"
	"fmt"
	"math/bits"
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
	lastP1 := byte(0)
	hasChars := byte(0)
	for _, ch := range in {
		// remap roygbv to 0-5 respectively
		// bits 2-4 of ascii code used to discriminate and magic number maps those in the right order
		index := byte(int(0x2501034>>(ch&0x1c)) & 0x7)
		hasChars |= 1 << index

		move := (index - byte(lastP1) + 6) % 6
		if move == 0 {
			move = 6
		}
		p1 += int(move)
		lastP1 = index
	}

	dups := len(in) - bits.OnesCount8(hasChars)
	hasR := hasChars & 1
	notR := hasChars & 0x3e
	sumNRSteps := 6*(bits.OnesCount8(notR)-1) + bits.TrailingZeros8(notR)

	p2 := dups*6 + int(hasR)*6 + sumNRSteps

	return p1, p2
}

var benchmark = false

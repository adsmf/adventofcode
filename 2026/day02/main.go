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
		index := colourIndex[ch]
		hasChars |= 1 << (index & 7)
		p1 += int(steps[(lastP1<<3|index)&63])
		lastP1 = index
	}

	dups := len(in) - bits.OnesCount8(hasChars)
	hasR := hasChars & 1
	notR := hasChars & 0x3e
	sumNRSteps := 6*(bits.OnesCount8(notR)-1) + bits.TrailingZeros8(notR)

	p2 := dups*6 + int(hasR)*6 + sumNRSteps

	return p1, p2
}

var steps = func() (lut [64]byte) {
	for from := range 6 {
		for to := range 6 {
			lut[from<<3|to] = byte((to-from+5)%6 + 1)
		}
	}
	return
}()

var colourIndex = func() (lut [256]byte) {
	for i, ch := range "roygbv" {
		lut[ch] = byte(i)
	}
	return
}()

var benchmark = false

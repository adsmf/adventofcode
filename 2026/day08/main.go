package main

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

func main() {
	seed, start, length := parse(input)
	p1, p2 := make([]byte, length), make([]byte, length)
	solve(seed, start, p1, p2)
	if !benchmark {
		fmt.Printf("Part 1: %s\n", string(p1))
		fmt.Printf("Part 2: %s\n", string(p2))
	}
}

func solve(seed string, start int, p1, p2 []byte) {
	generate(seed, p1, start-1, forward)
	generate(seed, p2, start-1+100000000000000, forward)
}

func generate(seed string, out []byte, pos, direction int) {
	for len(out) > 0 {
		if pos < len(seed) {
			out[0] = seed[pos]
			out, pos = out[1:], pos+direction
			continue
		}
		step, offset := stepAt(len(seed), pos)
		remainingInStep := step - offset
		if direction == backward {
			remainingInStep = offset + 1
		}
		runLen := min(remainingInStep, len(out))
		sourcePos := 2*step - 2 - offset
		generate(seed, out[:runLen], sourcePos, -direction)
		out, pos = out[runLen:], pos+runLen*direction
	}
}

func stepAt(seedLen, pos int) (step, offset int) {
	generatedPos := pos - seedLen
	step = (isqrt(8*generatedPos+1)-1)/2 + 1
	return step, generatedPos - step*(step-1)/2
}

func isqrt(x int) int {
	r := int(math.Sqrt(float64(x)))
	for r*r > x {
		r--
	}
	for (r+1)*(r+1) <= x {
		r++
	}
	return r
}

func parse(in string) (seed string, start, length int) {
	utils.EachLine(in, func(index int, line string) (done bool) {
		const prefix = "Seed: "
		if len(line) > len(prefix) && line[:len(prefix)] == prefix {
			seed = line[len(prefix):]
		}
		return true
	})
	utils.EachInteger(in, func(index, value int) (done bool) {
		if index == 0 {
			start = value
		} else {
			length = value
		}
		return index == 1
	})
	return seed, start, length
}

const (
	forward  = 1
	backward = -1
)

var benchmark = false

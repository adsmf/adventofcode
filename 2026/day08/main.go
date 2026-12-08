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
	for i := range p1 {
		p1[i] = charAt(seed, start-1+i)
	}
	start += 100000000000000
	for i := range p2 {
		p2[i] = charAt(seed, start-1+i)
	}
}

func charAt(seed string, p int) byte {
	l := len(seed)
	for p >= l {
		q := p - l
		n := (isqrt(8*q+1)-1)/2 + 1
		k := q - n*(n-1)/2
		p = 2*n - 2 - k
	}
	return seed[p]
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

var benchmark = false

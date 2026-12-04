package main

import (
	_ "embed"
	"fmt"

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
	combined := ""
	utils.EachLine(in, func(index int, line string) (done bool) {
		combined += line
		mi := minInstructions(line)
		p1 += mi
		return false
	})
	return p1, minInstructions(combined)
}

func minInstructions(in string) int {
	type searchEntry struct {
		known    string
		interval int
	}
	open := []searchEntry{{}}

	addIfValid := func(prefix string, interval int, ch byte) {
		valid := true
		for i := len(prefix) + interval; i < len(in); i += interval {
			chAt := in[i]
			if chAt != ch && chAt != '?' {
				valid = false
				break
			}
		}
		if valid {
			next := searchEntry{prefix + string(ch), interval}
			open = append(open, next)
		}
	}

	var cur searchEntry
	best := searchEntry{in, len(in)}
	for len(open) > 0 {
		cur, open = open[len(open)-1], open[:len(open)-1]
		kSize, kInt := len(cur.known), cur.interval
		if best.interval <= kInt {
			continue
		}
		if kInt > 0 && kSize == kInt {
			if best.interval >= kInt {
				best = cur
			}
			continue
		}
		var nextChars []byte
		switch in[kSize] {
		case '?':
			nextChars = []byte("roygbv")
		default:
			nextChars = []byte(in[kSize : kSize+1])
		}
		for _, ch := range nextChars {
			if kInt == 0 {
				for kInt := len(in); kInt > 0; kInt-- {
					addIfValid(cur.known, kInt, ch)
				}
			} else {
				addIfValid(cur.known, kInt, ch)
			}
		}
	}
	return best.interval
}

var benchmark = false

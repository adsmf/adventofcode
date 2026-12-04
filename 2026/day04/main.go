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
	combined := ""
	utils.EachLine(in, func(index int, line string) (done bool) {
		line = remap(line)
		combined += line
		mi := minInstructions(line)
		p1 += mi
		return false
	})
	return p1, minInstructions(combined)
}

func remap(line string) string {
	return strings.Map(func(ch rune) rune {
		//   slot: 7(?) 6(y) 5(v) 4(r) 3(o) 2(-) 1(g) 0(b)
		//   out:   3f   04   20   01   02   00   08   10
		return rune(byte(uint64(0x3f04200102000810) >> ((ch & 0x1c) << 1)))
	}, line)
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
			if chAt&ch == 0 {
				valid = false
				break
			}
			ch &= chAt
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
		ch := in[kSize]
		if kInt == 0 {
			for kInt := len(in); kInt > 0; kInt-- {
				addIfValid(cur.known, kInt, ch)
			}
		} else {
			addIfValid(cur.known, kInt, ch)
		}
	}
	return best.interval
}

var benchmark = false

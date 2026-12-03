package main

import (
	"bytes"
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input []byte

func main() {
	p1, p2 := solve()
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve() (int, int) {
	g := loadGrid()
	p1, p2 := 0, 0
	for y := 0; y < g.h-1; y++ {
		for x := 0; x < g.w-1; x++ {
			tl := point{x, y}
			if input[g.toIndex(tl)] != '#' {
				continue
			}

			for size := 1; size < min(g.w-x, g.h-y); size++ {
				for skew := 0; skew < min(x+1, g.h-y-size); skew++ {
					valid := true
					for _, p := range [3]point{
						{x + size, y + skew},
						{x + size - skew, y + size + skew},
						{x - skew, y + size},
					} {
						if input[g.toIndex(p)] != '#' {
							valid = false
							break
						}
					}
					if !valid {
						continue
					}
					if skew == 0 {
						p1++
					}
					p2++
				}
			}
		}
	}
	return p1, p2
}

type point struct{ x, y int }

type grid struct {
	h, w int
}

func loadGrid() grid {
	g := grid{}
	g.w = bytes.IndexByte(input, '\n')
	g.h = len(input)/g.w - 1
	return g
}

func (g grid) toIndex(p point) int { return p.x + p.y*(g.w+1) }

var benchmark = false

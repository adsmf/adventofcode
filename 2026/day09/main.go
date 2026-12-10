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
	g := grid{}
	g.load(in)
	if !g.collapse(nil) {
		panic("No solution")
	}
	p1 := g.score()
	g.enforceLoop()
	if !g.collapse(nil) {
		panic("No loop")
	}
	return p1, g.score()
}

type grid struct {
	state
	width, height int
	traces        int
	mustLoop      bool
	next          []int
	queued        []bool
}

type state struct {
	cells []options
	links []uint8
	ends  []int
	sizes []int
}

func (g *grid) load(in []byte) {
	g.cells = make([]options, 0, len(in))
	for _, ch := range in {
		if ch == '\n' {
			g.height++
			continue
		}
		g.cells = append(g.cells, optionMap[ch])
	}
	g.width = len(g.cells) / g.height
	g.queued = make([]bool, len(g.cells))
}

func (g *grid) enforceLoop() {
	g.mustLoop = true
	g.links = make([]uint8, len(g.cells))
	g.ends = make([]int, len(g.cells))
	g.sizes = make([]int, len(g.cells))
	for idx, cell := range g.cells {
		g.ends[idx], g.sizes[idx] = idx, 1
		if cell != optBlocked {
			g.traces++
		}
	}
}

func (g *grid) collapse(seed []int) bool {
	clear(g.queued)
	g.next = g.next[0:0]
	if seed == nil {
		for idx := range g.cells {
			g.push(idx)
		}
	}
	for _, idx := range seed {
		g.push(idx)
		g.pushAround(idx)
	}
	open := []int{}
	open, g.next = g.next, open
	for len(open) > 0 {
		for _, idx := range open {
			g.queued[idx] = false
			cell := g.cells[idx]
			for dir := dirUp; dir <= dirRight; dir++ {
				cell &= g.allowedFrom(idx, dir)
			}
			if cell == 0 {
				return false
			}
			if cell != g.cells[idx] {
				g.cells[idx] = cell
				g.pushAround(idx)
			}
			if g.mustLoop && !g.linkChains(idx) {
				return false
			}
		}
		open, g.next = g.next, open[0:0]
	}
	return true
}

func (g *grid) push(idx int) {
	if !g.queued[idx] && g.cells[idx] != optBlocked {
		g.next = append(g.next, idx)
		g.queued[idx] = true
	}
}

func (g *grid) pushAround(idx int) {
	for dir := dirUp; dir <= dirRight; dir++ {
		if n, ok := g.neighbour(idx, dir); ok {
			g.push(n)
		}
	}
}

func (g *grid) linkChains(idx int) bool {
	forbid := func(idx int, dir direction) bool {
		cell := g.cells[idx] &^ connections[dir]
		if cell == 0 {
			return false
		}
		if cell != g.cells[idx] {
			g.cells[idx] = cell
			g.push(idx)
			g.pushAround(idx)
		}
		return true
	}
	for dir := dirUp; dir <= dirRight; dir++ {
		if g.links[idx]&dir.bit() != 0 || g.cells[idx]&^connections[dir] != 0 {
			continue
		}
		n := g.neighbourIdx(idx, dir)
		g.links[idx] |= dir.bit()
		g.links[n] |= (dir ^ 1).bit()
		endA, endB := g.ends[idx], g.ends[n]
		if endA == n {
			if g.sizes[endA] != g.traces {
				return false
			}
			continue
		}
		size := g.sizes[endA] + g.sizes[endB]
		g.ends[endA], g.ends[endB] = endB, endA
		g.sizes[endA], g.sizes[endB] = size, size
		if size == g.traces {
			continue
		}
		for closeDir := dirUp; closeDir <= dirRight; closeDir++ {
			if g.links[endA]&closeDir.bit() != 0 {
				continue
			}
			if c, ok := g.neighbour(endA, closeDir); !ok || c != endB {
				continue
			}
			if !forbid(endA, closeDir) || !forbid(endB, closeDir^1) {
				return false
			}
		}
	}
	return true
}

func (g *grid) neighbourIdx(idx int, dir direction) int {
	n, _ := g.neighbour(idx, dir)
	return n
}

func (g *grid) allowedFrom(idx int, dir direction) options {
	connecting := connections[dir]
	n, ok := g.neighbour(idx, dir)
	if !ok || g.cells[n] == optBlocked {
		return ^connecting
	}
	back := connections[dir^1]
	allowed := options(0)
	if g.cells[n]&back != 0 {
		allowed |= connecting
	}
	if g.cells[n]&^back != 0 {
		allowed |= ^connecting
	}
	return allowed
}

func (g *grid) neighbour(idx int, dir direction) (int, bool) {
	x, y := idx%g.width, idx/g.width
	switch dir {
	case dirUp:
		y--
	case dirDown:
		y++
	case dirLeft:
		x--
	case dirRight:
		x++
	}
	if x < 0 || y < 0 || x >= g.width || y >= g.height {
		return 0, false
	}
	return x + y*g.width, true
}

func (g *grid) score() int {
	total := 0
	for idx, cell := range g.cells {
		if cell == optBlocked || bits.OnesCount8(uint8(cell)) != 1 {
			continue
		}
		x, y := idx%g.width, idx/g.width
		total += shapeCost[bits.TrailingZeros8(uint8(cell))] * (1 + y + 1000*x)
	}
	return total
}

type direction uint8

const (
	dirUp direction = iota
	dirDown
	dirLeft
	dirRight
)

func (d direction) bit() uint8 { return 1 << d }

type options uint8

const (
	optVertical options = 1 << iota
	optHorizontal
	optF
	opt7
	optL
	optJ
	optBlocked

	optAny = optVertical | optHorizontal | optF | opt7 | optL | optJ
	optMAX = 6
)

var connections = [...]options{
	dirUp:    optVertical | optL | optJ,
	dirDown:  optVertical | optF | opt7,
	dirLeft:  optHorizontal | opt7 | optJ,
	dirRight: optHorizontal | optF | optL,
}

var optionMap = [...]options{
	'#': optBlocked,
	'.': optAny,
	'|': optVertical,
	'-': optHorizontal,
	'F': optF,
	'7': opt7,
	'L': optL,
	'J': optJ,
}

var shapeCost = [...]int{2, 3, 5, 7, 11, 13}

var benchmark = false

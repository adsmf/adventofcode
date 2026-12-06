package main

import (
	_ "embed"
	"fmt"
	"math"
)

//go:embed input.txt
var input []byte

func main() {
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d,%d\n", p2.x, p2.y)
	}
}

func solve(in []byte) (int, point) {
	g := &lightGraph{}
	g.load(in)
	grid := lightGrid{}
	buildGrid(g, &grid)
	p2 := findTargetCoord(
		&grid,
		[]anchor{
			{1, point{47, 30}},
			{2, point{29, 59}},
			{3, point{56, 35}},
		},
		2026,
	)

	mid := grid.size / 2
	p1 := int(grid.at(mid, mid))
	return p1, p2
}

func findTargetCoord(grid *lightGrid, anchors []anchor, targetID nodeID) point {
	local := [maxID + 1]point{}
	for i, id := range grid.cells[:grid.size*grid.size] {
		local[id] = point{i % grid.size, i / grid.size}
	}
	transform := func(orientation int, p point) point {
		if orientation&4 != 0 {
			p.x, p.y = p.y, p.x
		}
		if orientation&1 != 0 {
			p.x = -p.x
		}
		if orientation&2 != 0 {
			p.y = -p.y
		}
		return p
	}
	for orientation := range 8 {
		first := transform(orientation, local[anchors[0].id])
		offset := point{anchors[0].pos.x - first.x, anchors[0].pos.y - first.y}
		valid := true
		for _, a := range anchors[1:] {
			p := transform(orientation, local[a.id])
			if p.x+offset.x != a.pos.x || p.y+offset.y != a.pos.y {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		posTarget := transform(orientation, local[targetID])
		posTarget.x += offset.x
		posTarget.y += offset.y
		return posTarget
	}
	panic("unable to orient")
}

const maxID = 2026

type nodeID uint16

type lightGraph struct {
	adj            [maxID + 1][4]nodeID
	neighbourCount [maxID + 1]uint8
	nodeCount      int
	size           int
}

func (g *lightGraph) load(in []byte) {
	linkOne := func(a, b nodeID) {
		g.adj[a][g.neighbourCount[a]] = b
		g.neighbourCount[a]++
	}
	link := func(a, b nodeID) {
		linkOne(a, b)
		linkOne(b, a)
	}

	accumulator := 0
	from := nodeID(0)
	for _, ch := range in {
		switch ch {
		case '-':
			from = nodeID(accumulator)
			accumulator = 0
		case ',':
			link(from, nodeID(accumulator))
			accumulator = 0
		case '\n':
			link(from, nodeID(accumulator))
			accumulator = 0
			from = 0
		default:
			accumulator = accumulator*10 + int(ch-'0')
		}
	}
	for _, d := range g.neighbourCount {
		if d > 0 {
			g.nodeCount++
		}
	}

	g.size = int(math.Sqrt(float64(g.nodeCount)))
}

func (g *lightGraph) neighbours(n nodeID) []nodeID {
	return g.adj[n][:g.neighbourCount[n]]
}

func buildGrid(graph *lightGraph, grid *lightGrid) {
	corner := nodeID(0)
	for id, d := range graph.neighbourCount {
		if d == 2 {
			corner = nodeID(id)
			break
		}
	}
	placed := [maxID + 1]bool{}
	size := graph.size
	grid.size = size

	grid.cells[0] = corner
	placed[corner] = true
	for col, cur := 1, corner; col < size; col++ {
		for _, next := range graph.neighbours(cur) {
			if !placed[next] && graph.neighbourCount[next] <= 3 {
				cur = next
				break
			}
		}
		grid.cells[col] = cur
		placed[cur] = true
	}

	for i := size; i < size*size; i++ {
		for _, next := range graph.neighbours(grid.cells[i-size]) {
			if !placed[next] {
				grid.cells[i] = next
				placed[next] = true
				break
			}
		}
	}
}

type point struct{ x, y int }

type anchor struct {
	id  nodeID
	pos point
}

type lightGrid struct {
	cells [maxID + 1]nodeID
	size  int
}

func (g *lightGrid) at(x, y int) nodeID { return g.cells[y*g.size+x] }

var benchmark = false

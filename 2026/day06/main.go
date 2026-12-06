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
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %s\n", p2)
	}
}

func solve(in string) (int, string) {
	g := &graph{}
	g.load(in)
	grid := buildGrid(g)
	lightPos := place2026(grid, []anchor{
		{1, point{47, 30}},
		{2, point{29, 59}},
		{3, point{56, 35}},
	})

	midRow := grid[len(grid)/2]
	p1 := int(midRow[len(midRow)/2])
	p2 := fmt.Sprintf("%d,%d", lightPos.x, lightPos.y)
	return p1, p2
}

type point struct{ x, y int }

type anchor struct {
	id  nodeID
	pos point
}

func place2026(grid [][]nodeID, anchors []anchor) point {
	local := [maxID + 1]point{}
	for y, row := range grid {
		for x, id := range row {
			local[id] = point{x, y}
		}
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
		pos2026 := transform(orientation, local[2026])
		pos2026.x += offset.x
		pos2026.y += offset.y
		return pos2026
	}
	panic("unable to orient")
}

const maxID = 2026

type nodeID uint16

type graph struct {
	adj            [maxID + 1][4]nodeID
	neighbourCount [maxID + 1]uint8
	nodeCount      int
	size           int
}

func (g *graph) load(in string) {
	link := func(a, b nodeID) {
		g.adj[a][g.neighbourCount[a]] = b
		g.neighbourCount[a]++
	}
	utils.EachLine(in, func(index int, line string) (done bool) {
		vals := utils.GetInts(line)
		if len(vals) == 0 {
			return false
		}
		from := nodeID(vals[0])
		for _, to := range vals[1:] {
			link(from, nodeID(to))
			link(nodeID(to), from)
		}
		return false
	})
	for _, d := range g.neighbourCount {
		if d > 0 {
			g.nodeCount++
		}
	}

	g.size = int(math.Sqrt(float64(g.nodeCount)))
}

func (g *graph) neighbours(n nodeID) []nodeID {
	return g.adj[n][:g.neighbourCount[n]]
}

func buildGrid(g *graph) [][]nodeID {
	corner := nodeID(0)
	for id, d := range g.neighbourCount {
		if d == 2 {
			corner = nodeID(id)
			break
		}
	}
	placed := [maxID + 1]bool{}

	row := make([]nodeID, 0, g.size)
	row = append(row, corner)

	placed[corner] = true
	for cur := corner; len(row) == 1 || g.neighbourCount[cur] != 2; {
		for _, next := range g.neighbours(cur) {
			if !placed[next] && g.neighbourCount[next] <= 3 {
				cur = next
				break
			}
		}
		row = append(row, cur)
		placed[cur] = true
	}
	grid := make([][]nodeID, 0, g.size)
	grid = append(grid, row)

	for i := 1; i < g.size; i++ {
		above := grid[len(grid)-1]
		row := make([]nodeID, g.size)
		for col, up := range above {
			for _, next := range g.neighbours(up) {
				if !placed[next] {
					row[col] = next
					placed[next] = true
					break
				}
			}
		}
		grid = append(grid, row)
	}
	return grid
}

var benchmark = false

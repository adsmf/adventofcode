package main

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input []byte

func main() {
	p1 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
	}
}

func solve(in []byte) int {
	s := schematic{}
	s.load(in)
	for range expansions {
		s.expand()
	}
	return s.traverse()
}

type schematic struct {
	rooms         [roomAlloc]room
	doors         [roomAlloc]matrix
	doorsNext     [roomAlloc]matrix
	roomIndex     [charAlloc]byte
	roomCount     int
	stable        bool
	width         int
	neighbourDoor [nodeAlloc]int16
	dist          [nodeAlloc]int
	queue         [nodeAlloc]bool
	open, next    [nodeAlloc]int16
	pending       int
	prev          [nodeAlloc]int16
	steps         [stepAlloc]step
	stepCount     int
}

func (s *schematic) load(in []byte) {
	var cur *room
	inMundane, row := false, 0
	utils.EachLine(in, func(index int, line []byte) (done bool) {
		switch {
		case len(line) == 0:
			inMundane = cur != nil && row > 0
			row = 0
		case line[len(line)-1] == ':':
			s.roomIndex[line[6]] = byte(s.roomCount)
			cur = &s.rooms[s.roomCount]
			s.roomCount++
		case inMundane:
			cur.width = len(line)
			copy(cur.mundane[row*len(line):], line)
			row++
		default:
			s.width = len(line)
			copy(cur.recursive[row*len(line):], line)
			row++
		}
		return
	})
	for id := range s.roomCount {
		r := &s.rooms[id]
		for i, ch := range r.recursive[:s.width*s.width] {
			r.recursive[i] = s.roomIndex[ch]
		}
		s.doors[id] = r.mundaneCosts()
	}
	for node := range s.width * s.width * sideAlloc {
		s.neighbourDoor[node] = -1
		if n, ok := s.neighbour(node/sideAlloc, direction(node%sideAlloc)); ok {
			s.neighbourDoor[node] = int16(n*sideAlloc + node%sideAlloc ^ 1)
		}
	}
}

func (s *schematic) expand() {
	if !s.stable {
		s.stable = true
		for id := range byte(s.roomCount) {
			loopFree, sameShape := s.survey(id)
			s.rooms[id].loopFree = loopFree
			s.stable = s.stable && sameShape
		}
	}
	for id := range byte(s.roomCount) {
		if s.rooms[id].pinned {
			s.doorsNext[id] = s.replay(id)
			continue
		}
		s.doorsNext[id] = s.doorCosts(id)
	}
	s.doors, s.doorsNext = s.doorsNext, s.doors
}

func (s *schematic) doorCosts(id byte) matrix {
	r := &s.rooms[id]
	m := isolated()
	for from := dirUp; from < dirRight; from++ {
		if s.stable && !s.doors[id].linksOnward(from) {
			continue
		}
		s.reset()
		s.push(s.port(from), -1, 0)
		s.settle(r.recursive[:])
		for to := from + 1; to <= dirRight; to++ {
			m[from][to] = s.dist[s.port(to)]
			m[to][from] = m[from][to]
			if s.stable && r.loopFree && m[from][to] != unreachable {
				s.record(id, from, to)
			}
		}
	}
	r.pinned = s.stable && r.loopFree
	return m
}

func (s *schematic) record(id byte, from, to direction) {
	r := &s.rooms[id]
	route := &r.routes[from][to]
	route.start = int16(s.stepCount)
	start := s.port(from)
	for node := s.port(to); node != start; node = int(s.prev[node]) {
		prev := int(s.prev[node])
		if prev/sideAlloc != node/sideAlloc {
			route.crossings++
			continue
		}
		s.steps[s.stepCount] = step{r.recursive[node/sideAlloc], direction(prev % sideAlloc), direction(node % sideAlloc)}
		s.stepCount++
	}
	route.end = int16(s.stepCount)
}

func (s *schematic) replay(id byte) matrix {
	m := isolated()
	for from := dirUp; from < dirRight; from++ {
		for to := from + 1; to <= dirRight; to++ {
			if s.doors[id][from][to] == unreachable {
				continue
			}
			route := &s.rooms[id].routes[from][to]
			cost := int(route.crossings)
			for _, st := range s.steps[route.start:route.end] {
				cost += s.doors[st.id][st.from][st.to]
			}
			m[from][to], m[to][from] = cost, cost
		}
	}
	return m
}

func (s *schematic) survey(id byte) (loopFree, sameShape bool) {
	cells := s.width * s.width
	g := groups{}
	for i := range cells * sideAlloc {
		g[i] = int16(i)
	}
	recursive := &s.rooms[id].recursive
	loopFree = true
	for node := range cells * sideAlloc {
		cell, side := node/sideAlloc, direction(node%sideAlloc)
		inner := &s.doors[recursive[cell]]
		for other := dirUp; other < side; other++ {
			if inner[other][side] != unreachable {
				loopFree = g.join(node, cell*sideAlloc+int(other)) && loopFree
				break
			}
		}
		if n := int(s.neighbourDoor[node]); n > node {
			loopFree = g.join(node, n) && loopFree
		}
	}
	for from := dirUp; from < dirRight; from++ {
		for to := from + 1; to <= dirRight; to++ {
			linked := g.root(s.port(from)) == g.root(s.port(to))
			if linked != (s.doors[id][from][to] != unreachable) {
				return loopFree, false
			}
		}
	}
	return loopFree, true
}

func (s *schematic) traverse() int {
	s.reset()
	for row := range s.width {
		s.push(row*s.width*sideAlloc+int(dirLeft), -1, 0)
	}
	s.settle(s.rooms[s.roomIndex[topRoom]].recursive[:])
	best := unreachable
	for row := range s.width {
		best = min(best, s.dist[((row+1)*s.width-1)*sideAlloc+int(dirRight)])
	}
	if best == unreachable {
		panic("no solution")
	}
	return best
}

func (s *schematic) port(side direction) int {
	mid, last := s.width/2, s.width-1
	x, y := mid, mid
	switch side {
	case dirUp:
		y = 0
	case dirDown:
		y = last
	case dirLeft:
		x = 0
	case dirRight:
		x = last
	}
	return (y*s.width+x)*sideAlloc + int(side)
}

func (s *schematic) reset() {
	for i := range s.width * s.width * sideAlloc {
		s.dist[i] = unreachable
	}
}

func (s *schematic) push(node, from, d int) {
	if d >= s.dist[node] {
		return
	}
	s.dist[node] = d
	s.prev[node] = int16(from)
	if !s.queue[node] {
		s.queue[node] = true
		s.next[s.pending] = int16(node)
		s.pending++
	}
}

func (s *schematic) settle(recursive []byte) {
	open := s.open[:0]
	for s.pending > 0 {
		open = append(open[:0], s.next[:s.pending]...)
		s.pending = 0
		for _, n16 := range open {
			node := int(n16)
			s.queue[node] = false
			cell, side := node/sideAlloc, direction(node%sideAlloc)
			d := s.dist[node]
			inner := &s.doors[recursive[cell]][side]
			for exit, cost := range inner {
				if cost != unreachable {
					s.push(cell*sideAlloc+exit, node, d+cost)
				}
			}
			if n := s.neighbourDoor[node]; n >= 0 {
				s.push(int(n), node, d+1)
			}
		}
	}
}

func (s *schematic) neighbour(cell int, dir direction) (int, bool) {
	x, y := cell%s.width, cell/s.width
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
	if x < 0 || y < 0 || x >= s.width || y >= s.width {
		return 0, false
	}
	return y*s.width + x, true
}

type room struct {
	recursive [gridAlloc]byte
	mundane   [gridAlloc]byte
	width     int
	routes    [sideAlloc][sideAlloc]route
	loopFree  bool
	pinned    bool
}

func (r *room) mundaneCosts() matrix {
	m := isolated()
	var dist, openBuf, nextBuf [gridAlloc]int
	for from := dirUp; from < dirRight; from++ {
		for i := range r.width * r.width {
			dist[i] = unreachable
		}
		start := r.door(from)
		dist[start] = 0
		open, next := append(openBuf[:0], start), nextBuf[:0]
		for len(open) > 0 {
			for _, pos := range open {
				for dir := dirUp; dir <= dirRight; dir++ {
					n, ok := r.step(pos, dir)
					if ok && dist[n] == unreachable {
						dist[n] = dist[pos] + 1
						next = append(next, n)
					}
				}
			}
			open, next = next, open[0:0]
		}
		for to := from + 1; to <= dirRight; to++ {
			m[from][to] = dist[r.door(to)]
			m[to][from] = m[from][to]
		}
	}
	return m
}

func (r *room) door(side direction) int {
	mid, last := r.width/2, r.width-1
	switch side {
	case dirUp:
		return mid
	case dirDown:
		return last*r.width + mid
	case dirLeft:
		return mid * r.width
	default:
		return mid*r.width + last
	}
}

func (r *room) step(pos int, dir direction) (int, bool) {
	x, y := pos%r.width, pos/r.width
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
	if x < 0 || y < 0 || x >= r.width || y >= r.width || r.mundane[y*r.width+x] != '.' {
		return 0, false
	}
	return y*r.width + x, true
}

type matrix [sideAlloc][sideAlloc]int

func isolated() matrix {
	m := matrix{}
	for from := dirUp; from <= dirRight; from++ {
		for to := from + 1; to <= dirRight; to++ {
			m[from][to], m[to][from] = unreachable, unreachable
		}
	}
	return m
}

func (m *matrix) linksOnward(from direction) bool {
	for to := from + 1; to <= dirRight; to++ {
		if m[from][to] != unreachable {
			return true
		}
	}
	return false
}

type route struct{ start, end, crossings int16 }

type step struct {
	id       byte
	from, to direction
}

type groups [nodeAlloc]int16

func (g *groups) root(n int) int {
	for int(g[n]) != n {
		g[n] = g[g[n]]
		n = int(g[n])
	}
	return n
}

func (g *groups) join(a, b int) bool {
	ra, rb := g.root(a), g.root(b)
	if ra == rb {
		return false
	}
	g[ra] = int16(rb)
	return true
}

type direction uint8

const (
	dirUp direction = iota
	dirDown
	dirLeft
	dirRight
)

const (
	sideAlloc   = 4
	roomAlloc   = 64
	charAlloc   = 128
	gridSize    = 19
	gridAlloc   = gridSize * gridSize
	nodeAlloc   = gridAlloc * sideAlloc
	stepAlloc   = 4096
	expansions  = 8
	topRoom     = 'T'
	unreachable = math.MaxInt
)

var benchmark = false

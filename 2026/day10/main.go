package main

import (
	_ "embed"
	"fmt"
	"math/bits"
)

//go:embed input.txt
var input []byte

const (
	regionAlloc = 5000
	maxSteps    = 1000
	unreachable = ^uint16(0)
)

func main() {
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve(in []byte) (int, int) {
	p1, p2 := 1, 1
	for len(in) > 0 {
		var robots []*robot
		robots, in = loadRegion(in)
		separate := 0
		for _, r := range robots {
			separate += int(r.dist[0])
		}
		p1 *= separate
		p2 *= sharedMoves(robots)
	}
	return p1, p2
}

func loadRegion(in []byte) ([]*robot, []byte) {
	width, end := 0, len(in)
	var starts []int
	for i := 0; i < end; i++ {
		switch in[i] {
		case '\n':
			if width == 0 {
				width = i + 1
			}
			if i+1 < len(in) && in[i+1] == '\n' {
				end = i + 1
			}
		case '@':
			starts = append(starts, i)
		}
	}
	var index [regionAlloc]uint16
	robots := make([]*robot, len(starts))
	shift := uint(0)
	for i, start := range starts {
		robots[i] = explore(in[:end], width, start, &index)
		cellBits := bits.Len(uint(robots[i].size() - 1))
		robots[i].shift, robots[i].mask = shift, state(1)<<cellBits-1
		shift += uint(cellBits)
	}
	if shift > 64 {
		panic("Too many positions")
	}
	for end < len(in) && in[end] == '\n' {
		end++
	}
	return robots, in[end:]
}

type robot struct {
	moves   [4][]uint16
	enters  [4][]uint16
	shelter []bool
	dist    []uint16
	shift   uint
	mask    state
}

func (r *robot) size() int                     { return len(r.shelter) }
func (r *robot) at(s state) uint16             { return uint16(s >> r.shift & r.mask) }
func (r *robot) place(s state, c uint16) state { return s&^(r.mask<<r.shift) | state(c)<<r.shift }

func (r *robot) eachPrev(cell, dir int, callback func(prev int)) {
	if int(r.moves[dir][cell]) == cell {
		callback(cell)
	}
	if prev := r.enters[dir][cell]; prev != unreachable {
		callback(int(prev))
	}
}

func backtrack(dist []uint16, isGoal func(int) bool, eachPrev func(int, int, func(int))) {
	open, next := []int{}, []int{}
	for i := range dist {
		dist[i] = unreachable
		if isGoal(i) {
			dist[i] = 0
			open = append(open, i)
		}
	}
	steps := uint16(1)
	visit := func(prev int) {
		if dist[prev] == unreachable {
			dist[prev] = steps
			next = append(next, prev)
		}
	}
	for ; len(open) > 0; steps++ {
		for _, cur := range open {
			for dir := range 4 {
				eachPrev(cur, dir, visit)
			}
		}
		open, next = next, open[0:0]
	}
}

func explore(cells []byte, width, start int, index *[regionAlloc]uint16) *robot {
	dirs := [4]int{-width, width, -1, 1}
	open := func(pos int) bool { return pos >= 0 && pos < len(cells) && cells[pos] != '#' && cells[pos] != '\n' }
	seen := [regionAlloc]bool{}
	seen[start] = true
	area := []int{start}
	index[start] = 0
	for i := 0; i < len(area); i++ {
		for _, d := range dirs {
			next := area[i] + d
			if open(next) && !seen[next] {
				seen[next] = true
				index[next] = uint16(len(area))
				area = append(area, next)
			}
		}
	}
	r := &robot{shelter: make([]bool, len(area))}
	for dir := range 4 {
		r.moves[dir] = make([]uint16, len(area))
		r.enters[dir] = make([]uint16, len(area))
		for cell := range area {
			r.enters[dir][cell] = unreachable
		}
	}
	for cell, pos := range area {
		r.shelter[cell] = cells[pos] == 'S'
		for dir, d := range dirs {
			r.moves[dir][cell] = uint16(cell)
			if open(pos + d) {
				r.moves[dir][cell] = index[pos+d]
				r.enters[dir][index[pos+d]] = uint16(cell)
			}
		}
	}
	r.dist = make([]uint16, len(area))
	backtrack(r.dist, func(cell int) bool { return r.shelter[cell] }, r.eachPrev)
	return r
}

type pair struct {
	a, b *robot
	dist []uint16
}

func newPair(a, b *robot) pair {
	p := pair{a, b, make([]uint16, a.size()*b.size())}
	w := b.size()
	backtrack(p.dist,
		func(cell int) bool { return a.shelter[cell/w] && b.shelter[cell%w] },
		func(cell, dir int, callback func(int)) {
			a.eachPrev(cell/w, dir, func(prevA int) {
				b.eachPrev(cell%w, dir, func(prevB int) { callback(prevA*w + prevB) })
			})
		})
	return p
}

func (p pair) at(s state) int { return int(p.dist[int(p.a.at(s))*p.b.size()+int(p.b.at(s))]) }

type state uint64

func sharedMoves(robots []*robot) int {
	var pairs []pair
	if len(robots) > 2 {
		for i, a := range robots {
			for _, b := range robots[i+1:] {
				pairs = append(pairs, newPair(a, b))
			}
		}
	}
	estimate := func(s state) int {
		est := 0
		for _, r := range robots {
			est = max(est, int(r.dist[r.at(s)]))
		}
		for _, p := range pairs {
			est = max(est, p.at(s))
		}
		return est
	}
	sheltered := func(s state) bool {
		for _, r := range robots {
			if !r.shelter[r.at(s)] {
				return false
			}
		}
		return true
	}
	steps := map[state]int{0: 0}
	var buckets [maxSteps][]queueItem
	buckets[estimate(0)] = append(buckets[estimate(0)], queueItem{0, 0})
	for priority := range buckets {
		for len(buckets[priority]) > 0 {
			bucket := buckets[priority]
			cur := bucket[len(bucket)-1]
			buckets[priority] = bucket[:len(bucket)-1]
			if cur.steps > steps[cur.node] {
				continue
			}
			if sheltered(cur.node) {
				return cur.steps
			}
			for dir := range 4 {
				next := state(0)
				for _, r := range robots {
					next = r.place(next, r.moves[dir][r.at(cur.node)])
				}
				if known, found := steps[next]; found && known <= cur.steps+1 {
					continue
				}
				steps[next] = cur.steps + 1
				p := cur.steps + 1 + estimate(next)
				buckets[p] = append(buckets[p], queueItem{next, cur.steps + 1})
			}
		}
	}
	panic("No solution")
}

type queueItem struct {
	node  state
	steps int
}

var benchmark = false

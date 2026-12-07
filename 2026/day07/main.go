package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

const (
	maxNodes = 1024
	maxTerms = 16
)

func main() {
	p1, p2 := solve()
	if !benchmark {
		fmt.Printf("Part 1: %v\n", p1)
		fmt.Printf("Part 2: %v\n", p2)
	}
}

func solve() (point, point) {
	ids := make(map[string]nodeID, maxNodes)
	idOf := func(name string) nodeID {
		if id, found := ids[name]; found {
			return id
		}
		id := nodeID(len(ids))
		ids[name] = id
		return id
	}
	shovelID, xID := nodeID(-1), nodeID(-1)
	ls := linearSystem{
		equations: make([]equation, 0, maxNodes),
	}
	utils.EachLine(input, func(index int, line string) (done bool) {
		words := strings.Split(line, " ")
		name := words[0]
		id := idOf(name)
		switch name {
		case "SHOVEL":
			shovelID = id
		case "X":
			xID = id
		}
		eq := equation{}
		switch {
		case words[2] == "at":
			pos := utils.GetInts(words[3])
			eq.addTerm(id, 1)
			eq.rhs = point{pos[0], pos[1]}
		case words[2] == "between":
			eq.addTerm(id, 2)
			eq.addTerm(idOf(words[3]), -1)
			eq.addTerm(idOf(words[5]), -1)
		case words[3] == "from":
			pos := utils.GetInts(words[2])
			eq.addTerm(id, 1)
			eq.addTerm(idOf(words[4]), -1)
			eq.rhs = point{pos[0], pos[1]}
		default:
			panic(fmt.Sprintf("unhandled line: %s", words))
		}
		ls.add(eq)
		return false
	})
	return ls.resolve(shovelID), ls.resolve(xID)
}

type linearSystem struct {
	equations []equation
	pivot     [maxNodes]int
}

func (ls *linearSystem) add(eq equation) {
	ls.reduce(&eq, noNode)
	if eq.numTerms == 0 {
		if eq.rhs != (point{}) {
			panic("contradiction")
		}
		return
	}
	newPivot := eq.terms[0].id
	ls.equations = append(ls.equations, eq)
	ls.pivot[newPivot] = len(ls.equations)
}

func (ls *linearSystem) resolve(id nodeID) point {
	eq := ls.equations[ls.pivot[id]-1]
	ls.reduce(&eq, id)
	if eq.numTerms != 1 {
		panic("not fully determined")
	}
	c := eq.terms[0].coefficient
	if eq.rhs.x%c != 0 || eq.rhs.y%c != 0 {
		panic("non integral position")
	}
	return point{eq.rhs.x / c, eq.rhs.y / c}
}

func (ls *linearSystem) reduce(eq *equation, keep nodeID) {
	for reduced := true; reduced; {
		reduced = false
		for i := range eq.numTerms {
			id := eq.terms[i].id
			if id != keep && ls.pivot[id] != 0 {
				eq.eliminate(&ls.equations[ls.pivot[id]-1], id)
				reduced = true
				break
			}
		}
	}
}

type equation struct {
	terms    [maxTerms]term
	numTerms int
	rhs      point
}

func (e *equation) addTerm(id nodeID, coefficient int) {
	for i := range e.numTerms {
		t := e.terms[i]
		if t.id == id {
			t.coefficient += coefficient
			if t.coefficient == 0 {
				e.numTerms--
				e.terms[i] = e.terms[e.numTerms]
				return
			}
			e.terms[i] = t
			return
		}
	}
	e.terms[e.numTerms] = term{id, coefficient}
	e.numTerms++
}

func (e *equation) coefficient(id nodeID) int {
	for i := range e.numTerms {
		t := e.terms[i]
		if t.id == id {
			return t.coefficient
		}
	}
	return 0
}

func (e *equation) eliminate(pivot *equation, id nodeID) {
	c := e.coefficient(id)
	if c == 0 {
		return
	}
	pivotCoefficient := pivot.coefficient(id)
	for i := range e.numTerms {
		e.terms[i].coefficient *= pivotCoefficient
	}
	e.rhs = e.rhs.mult(pivotCoefficient)
	for i := range pivot.numTerms {
		t := pivot.terms[i]
		e.addTerm(t.id, -t.coefficient*c)
	}
	e.rhs = e.rhs.sub(pivot.rhs.mult(c))
	e.normalise()
}

func (e *equation) normalise() {
	g := 0
	for i := range e.numTerms {
		g = utils.GreatestCommonDivisorInt(g, utils.IntAbs(e.terms[i].coefficient))
	}
	g = utils.GreatestCommonDivisorInt(g, utils.IntAbs(e.rhs.x))
	g = utils.GreatestCommonDivisorInt(g, utils.IntAbs(e.rhs.y))
	if g > 1 {
		for i := range e.numTerms {
			e.terms[i].coefficient /= g
		}
		e.rhs = e.rhs.div(g)
	}
}

type term struct {
	id          nodeID
	coefficient int
}

type nodeID int

const noNode nodeID = -1

type point struct{ x, y int }

func (p point) mult(factor int) point { return point{p.x * factor, p.y * factor} }
func (p point) div(factor int) point  { return point{p.x / factor, p.y / factor} }
func (p point) sub(o point) point     { return point{p.x - o.x, p.y - o.y} }

func (p point) String() string {
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

var benchmark = false

package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

func main() {
	p1 := part1(input)
	p2 := part2(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func part1(in string) int {
	prog := program{}
	prog = prog.load(in)
	return prog.run(2026)
}

func part2(in string) int {
	prog := program{}
	prog = prog.load(in)
	return prog.countInputs(2026)
}

type program []instruction

func (p program) load(in string) program {
	utils.EachLine(in, func(index int, line string) (done bool) {
		parts := strings.Split(line, " ")
		inst := p.parseInstParts(parts[2:])
		p = append(p, inst)
		return
	})
	return p
}

func (p program) parseInstParts(parts []string) instruction {
	inst := instruction{}
	inst.v1 = p.makeOperand(parts[0])
	inst.v2 = p.makeOperand(parts[2])
	switch parts[1][0] {
	case '+':
		inst.op = opAdd
	case '-':
		inst.op = opSubtract
	case '<':
		inst.op = opLessThan
	case '>':
		inst.op = opGreaterThan
	default:
		panic("unhandled op")
	}
	if len(parts) > 3 {
		cond := p.parseInstParts(parts[4:])
		inst.condition = &cond
	}
	return inst
}

func (p program) makeOperand(s string) int {
	if s == "acc" {
		return 0
	}
	return utils.MustInt[int](s)
}

func (p program) run(initial int) int {
	acc := initial
	for _, inst := range p {
		acc = inst.eval(acc)
	}
	return acc
}

func (p program) countInputs(target int) int {
	open := []span{{target, target}}
	next := []span{}
	for i := len(p) - 1; i >= 0; i-- {
		inst := p[i]
		for _, s := range open {
			if inst.condition != nil {
				next = s.clip(inst.condition, false, next)
			}
			next = inst.evalReverse(s).clip(inst.condition, true, next)
		}
		open, next = merge(next), open[0:0]
	}
	count := 0
	for _, s := range open {
		count += s.high - s.low + 1
	}
	return count
}

func merge(spans []span) []span {
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.low, b.low) })
	out := spans[0:0]
	for _, s := range spans {
		if len(out) > 0 && s.low <= out[len(out)-1].high+1 {
			out[len(out)-1].high = max(out[len(out)-1].high, s.high)
			continue
		}
		out = append(out, s)
	}
	return out
}

type span struct{ low, high int }

func (s span) clip(cond *instruction, want bool, out []span) []span {
	if cond != nil {
		switch {
		case cond.op == opLessThan && want:
			s.high = min(s.high, cond.v2-1)
		case cond.op == opLessThan:
			s.low = max(s.low, cond.v2)
		case cond.op == opGreaterThan && want:
			s.low = max(s.low, cond.v2+1)
		case cond.op == opGreaterThan:
			s.high = min(s.high, cond.v2)
		default:
			panic("unhandled condition")
		}
	}
	if s.low > s.high {
		return out
	}
	return append(out, s)
}

type instruction struct {
	op        operation
	v1, v2    int
	condition *instruction
}

func (i instruction) eval(acc int) int {
	if !i.conditionMatch(acc) {
		return acc
	}
	switch i.op {
	case opAdd:
		v1, v2 := i.values(acc)
		return v1 + v2
	case opSubtract:
		v1, v2 := i.values(acc)
		return v1 - v2
	default:
		panic("unhandled eval op")
	}
}

func (i instruction) evalReverse(s span) span {
	switch {
	case i.op == opAdd && i.v1 == 0:
		return span{s.low - i.v2, s.high - i.v2}
	case i.op == opSubtract && i.v2 == 0:
		return span{i.v1 - s.high, i.v1 - s.low}
	default:
		panic("unhandled instruction")
	}
}

func (i instruction) values(acc int) (int, int) {
	v1, v2 := i.v1, i.v2
	if v1 == 0 {
		v1 = acc
	}
	if v2 == 0 {
		v2 = acc
	}
	return v1, v2
}

func (i instruction) conditionMatch(acc int) bool {
	if i.condition == nil {
		return true
	}
	v1, v2 := i.condition.values(acc)
	switch i.condition.op {
	case opGreaterThan:
		return v1 > v2
	case opLessThan:
		return v1 < v2
	default:
		panic("condition eval")
	}
}

type operation uint8

const (
	opAdd operation = iota
	opSubtract
	opGreaterThan
	opLessThan
)

var benchmark = false

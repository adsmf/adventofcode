package main

import (
	_ "embed"
	"fmt"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

func main() {
	// p1 := part1(input)
	// p2 := part2(input)
	p1, p2 := solve(input)
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve(in string) (int, int) {
	ops := loadOps(in)
	foundP1 := make(map[int]bool, 100)
	foundP2 := make(map[int]bool, 10000)
	type searchEntry struct {
		val        int
		len        int
		inv1, inv2 bool
	}
	open := make([]searchEntry, 0, 3000)
	next := make([]searchEntry, 0, 3000)
	open = append(open, searchEntry{})
	for len(open) > 0 {
		for _, se := range open {
			for _, op := range ops {
				ne := searchEntry{
					len: se.len + 1,
					val: op.Apply(se.val),
				}
				add := false
				ne.inv1 = se.inv1 || ne.len > 3
				ne.inv2 = se.inv2 || ne.val > 9999
				if !ne.inv1 && !foundP1[ne.val] {
					foundP1[ne.val] = true
					add = true
				}
				if !ne.inv2 && !foundP2[ne.val] {
					foundP2[ne.val] = true
					add = true
				}
				if add {
					next = append(next, ne)
				}
			}
		}
		open, next = next, open[0:0]
	}
	p1 := 0
	for val := range foundP1 {
		p1 += val
	}
	p2 := 0
	for val := range foundP2 {
		p2 += val
	}
	return p1, p2
}

func loadOps(in string) []Operation {
	ops := make([]Operation, 0, 10)

	utils.EachSection(in, ' ', func(index int, value string) (done bool) {
		switch value[2] {
		case ']':
			ops = append(ops, Operation{
				id:   opType,
				arg1: int(value[1] - '0'),
			})
		case '-':
			ops = append(ops, Operation{
				id:   opReplace,
				arg1: int(value[1] - '0'),
				arg2: int(value[4] - '0'),
			})
		case 'c':
			ops = append(ops, Operation{id: opOctal})
		case 'k':
			ops = append(ops, Operation{id: opDelete})
		default:
			switch value[1] {
			case '*':
				ops = append(ops, Operation{
					id:   opMultiply,
					arg1: int(value[2] - '0'),
				})
			case '/':
				ops = append(ops, Operation{
					id:   opDivide,
					arg1: int(value[2] - '0'),
				})
			}
		}
		return false
	})
	return ops
}

type Operation struct {
	id   operationID
	arg1 int
	arg2 int
}

func (o Operation) Apply(in int) int {
	switch o.id {
	case opType:
		return in*10 + o.arg1
	case opMultiply:
		return in * o.arg1
	case opDivide:
		return in / o.arg1
	case opDelete:
		return in / 10
	case opOctal:
		out, mul := 0, 1
		for ; in > 0; in /= 8 {
			out += (in % 8) * mul
			mul *= 10
		}
		return out
	case opReplace:
		if in == 0 && o.arg1 == 0 {
			return o.arg2
		}
		out, mul := 0, 1
		for ; in > 0; in /= 10 {
			d := in % 10
			if d == o.arg1 {
				d = o.arg2
			}
			out += d * mul
			mul *= 10
		}
		return out
	default:
		panic("Unhandled")
	}
}

func (o Operation) String() string {
	switch o.id {
	case opType:
		return fmt.Sprintf("[%d]", o.arg1)
	case opMultiply:
		return fmt.Sprintf("[*%d]", o.arg1)
	case opDivide:
		return fmt.Sprintf("[/%d]", o.arg1)
	case opReplace:
		return fmt.Sprintf("[%d->%d]", o.arg1, o.arg2)
	case opOctal:
		return "[oct]"
	case opDelete:
		return "[bksp]"
	default:
		return ""
	}
}

type operationID int

const (
	opUnknown operationID = iota
	opType
	opMultiply
	opDivide
	opReplace
	opOctal
	opDelete
)

var benchmark = false

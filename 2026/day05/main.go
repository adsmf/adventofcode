package main

import (
	_ "embed"
	"fmt"

	"github.com/adsmf/adventofcode/utils"
	"golang.org/x/exp/constraints"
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
	opsRaw, numOps := loadOps(in)
	ops := opsRaw[:numOps]
	found := foundSet{}

	open := make([]uint32, 0, 3000)
	next := make([]uint32, 0, 3000)
	open = append(open, 0)

	for range 3 {
		open, next = search(open, next, ops, &found)
	}
	p1 := sumFound(&found)
	for len(open) > 0 {
		open, next = search(open, next, ops, &found)
	}
	return p1, sumFound(&found)
}

func sumFound(found *foundSet) int {
	total := 0
	for i, f := range found {
		if f {
			total += i
		}
	}
	return total
}

func search(open, next []uint32, ops []Operation, found *foundSet) ([]uint32, []uint32) {
	for _, val := range open {
		for _, op := range ops {
			newVal := op.Apply(val)
			if newVal <= 9999 && !found[newVal] {
				found[newVal] = true
				next = append(next, newVal)
			}
		}
	}
	return next, open[0:0]
}

func loadOps(in string) ([10]Operation, int) {
	ops := [10]Operation{}
	numOps := 0

	utils.EachSection(in, ' ', func(index int, value string) (done bool) {
		numOps++
		switch value[2] {
		case ']':
			ops[index] = Operation{
				id:   opType,
				arg1: int(value[1] - '0'),
			}
		case '-':
			ops[index] = Operation{
				id:   opReplace,
				arg1: int(value[1] - '0'),
				arg2: int(value[4] - '0'),
			}
		case 'c':
			ops[index] = Operation{id: opOctal}
		case 'k':
			ops[index] = Operation{id: opDelete}
		default:
			switch value[1] {
			case '*':
				ops[index] = Operation{
					id:   opMultiply,
					arg1: int(value[2] - '0'),
				}
			case '/':
				ops[index] = Operation{
					id:   opDivide,
					arg1: int(value[2] - '0'),
				}
			}
		}
		return false
	})
	return ops, numOps
}

type foundSet [10000]bool

type Operation struct {
	id   operationID
	arg1 int
	arg2 int
}

func (o Operation) Apply[T constraints.Integer](in T) T {
	switch o.id {
	case opType:
		return in*10 + T(o.arg1)
	case opMultiply:
		return in * T(o.arg1)
	case opDivide:
		return in / T(o.arg1)
	case opDelete:
		return in / 10
	case opOctal:
		out, mul := T(0), T(1)
		for ; in > 0; in /= 8 {
			out += T(in%8) * mul
			mul *= 10
		}
		return out
	case opReplace:
		if in == 0 && o.arg1 == 0 {
			return T(o.arg2)
		}
		out, mul := T(0), T(1)
		for ; in > 0; in /= 10 {
			d := in % 10
			if d == T(o.arg1) {
				d = T(o.arg2)
			}
			out += d * T(mul)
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

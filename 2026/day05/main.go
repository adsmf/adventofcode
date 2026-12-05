package main

import (
	_ "embed"
	"fmt"

	"github.com/adsmf/adventofcode/utils"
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
	addFound := func(newVal uint32) {
		if newVal <= 9999 && !found[newVal] {
			found[newVal] = true
			next = append(next, newVal)
		}
	}
	for _, op := range ops {
		arg1 := uint32(op.arg1)
		switch op.id {
		case opType:
			for _, val := range open {
				addFound(val*10 + arg1)
			}
		case opMultiply:
			for _, val := range open {
				addFound(val * arg1)
			}
		case opDivide:
			for _, val := range open {
				addFound(val / arg1)
			}
		case opDelete:
			for _, val := range open {
				addFound(val / 10)
			}
		case opOctal:
			for _, val := range open {
				addFound(toOctal(val))
			}
		case opReplace:
			arg2 := uint32(op.arg2)
			for _, val := range open {
				addFound(replaceDigit(val, arg1, arg2))
			}
		default:
			panic("Unhandled")
		}
	}
	return next, open[0:0]
}

//go:noinline
func toOctal(val uint32) uint32 {
	out, mul := uint32(0), uint32(1)
	for ; val > 0; val /= 8 {
		out += val % 8 * mul
		mul *= 10
	}
	return out
}

//go:noinline
func replaceDigit(val, from, to uint32) uint32 {
	if val == 0 && from == 0 {
		return to
	}
	out, mul := uint32(0), uint32(1)
	for ; val > 0; val /= 10 {
		d := val % 10
		if d == from {
			d = to
		}
		out += d * mul
		mul *= 10
	}
	return out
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

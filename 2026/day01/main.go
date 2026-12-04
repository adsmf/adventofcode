package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/adsmf/adventofcode/utils"
)

//go:embed input.txt
var input string

func main() {
	p1, p2 := solve()
	if !benchmark {
		fmt.Printf("Part 1: %d\n", p1)
		fmt.Printf("Part 2: %d\n", p2)
	}
}

func solve() (int, int) {
	counts := [1000]int{}
	vals := make([]int, 0, 1000)
	utils.EachInteger(input, func(index, value int) (done bool) {
		counts[value]++
		if counts[value] == 1 {
			vals = append(vals, value)
		}
		return false
	})

	slices.SortFunc(vals, func(a, b int) int {
		return counts[b] - counts[a]
	})

	mul := func(nums ...int) int {
		total := 1
		for _, num := range nums {
			total *= num
		}
		return total
	}

	return mul(vals[:3]...), mul(vals[len(vals)-3:]...)
}

var benchmark = false

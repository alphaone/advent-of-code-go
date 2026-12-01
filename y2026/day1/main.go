package day1

import (
	"maps"
	"slices"

	"github.com/alphaone/advent/utils/sliceutils"
)

func solvePartA(input []int) int {
	res := findMostFrequent(input)
	if len(res) < 3 {
		panic("no enough distinct inputs")
	}
	return res[0] * res[1] * res[2]
}

func solvePartB(input []int) int {
	res := findMostFrequent(input)
	if len(res) < 3 {
		panic("no enough distinct inputs")
	}
	slices.Reverse(res)
	return res[0] * res[1] * res[2]
}

func findMostFrequent(input []int) []int {
	freqs := sliceutils.Frequencies(input)
	ks := slices.SortedFunc(maps.Keys(freqs), func(a, b int) int {
		return freqs[b] - freqs[a]
	})
	return ks
}

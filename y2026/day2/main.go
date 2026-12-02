package day2

import (
	"slices"

	"github.com/alphaone/advent/utils/sliceutils"
)

var (
	WAYPOINTS  = "roygbvroygbv"
	REARRANGED = "rvbgyo"
)

func distance(from, to rune) int {
	idx1 := slices.Index([]rune(WAYPOINTS), from)
	tail := []rune(WAYPOINTS)[idx1+1:]
	idx2 := slices.Index(tail, to)

	return idx2 + 1
}

func solvePartA(input string) int {
	cur := 'r'
	dst := 0
	for _, r := range input {
		dst += distance(cur, r)
		cur = r
	}
	return dst
}

func solvePartB(input string) int {
	freqs := sliceutils.Frequencies([]rune(input))

	maxDst := 1
	for _, r := range "rvbgyo" {
		if cnt, ok := freqs[r]; ok {
			maxDst += 6*cnt - 1
		} else {
			maxDst -= 1
		}
	}
	return maxDst
}

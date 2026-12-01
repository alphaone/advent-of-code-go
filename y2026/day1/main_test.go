package day1

import (
	"testing"

	"github.com/alphaone/advent/utils"
	"github.com/stretchr/testify/assert"
)

var exampleA = []int{
	57,
	57,
	55,
	57,
	76,
	78,
	57,
	45,
	43,
	78,
	43,
	76,
	43,
	78,
	57,
	45,
	57,
	76,
	43,
	43,
	76,
}

func TestExampleA(t *testing.T) {
	assert.Equal(t, 186276, solvePartA(exampleA))
}

func TestFindMostFrequent(t *testing.T) {
	assert.Equal(t, []int{57, 43, 76, 78, 45, 55}, findMostFrequent(exampleA))
}

func TestSolutionA(t *testing.T) {
	input := utils.LoadInts("input.txt")
	assert.Equal(t, 261880080, solvePartA(input))
}

func TestSolutionB(t *testing.T) {
	input := utils.LoadInts("input.txt")
	assert.Equal(t, 80366627, solvePartB(input))
}

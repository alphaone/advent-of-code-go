package day2

import (
	"testing"

	"github.com/alphaone/advent/utils"
	"github.com/stretchr/testify/assert"
)

func TestDistnace(t *testing.T) {
	assert.Equal(t, 1, distance('r', 'o'))
	assert.Equal(t, 3, distance('o', 'b'))
	assert.Equal(t, 6, distance('b', 'b'))
	assert.Equal(t, 1, distance('b', 'v'))
	assert.Equal(t, 5, distance('v', 'b'))
}

func TestExampleA(t *testing.T) {
	assert.Equal(t, 16, solvePartA("obbvb"))
}

func TestSolutionA(t *testing.T) {
	input := utils.LoadString("input.txt")
	assert.Equal(t, 3457, solvePartA(input))
}

func TestExampleB(t *testing.T) {
	// assert.Equal(t, 33, solvePartB("vrvbvg"))
	assert.Equal(t, 55, solvePartB("groovyyoyo"))
	assert.Equal(t, 103, solvePartB("roygbvroygbvroygbv"))
}

func TestSolumtionB(t *testing.T) {
	input := utils.LoadString("input.txt")
	assert.Equal(t, 5581, solvePartB(input))
}

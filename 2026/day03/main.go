package main

import (
	"fmt"
	"strings"

	"aoc/internal/aoc"
)
func checkForSquares(input string, treeRow int, treeCol int, width int, stride int) int {
	totalSquares := 0
	for col := treeCol + 1; col < width; col++ {
		c := input[(treeRow*stride) + col]
		if c == '#'{
			sideLength := col - treeCol
			if sideLength + treeRow >= width {
				continue
			}
			bottomLeft := input[((treeRow + sideLength)*stride) + treeCol]
			bottomRight := input[((treeRow + sideLength)*stride) + col]
			if bottomLeft == '#' && bottomRight == '#' {
				totalSquares++
			}
		}
	}
	return totalSquares
}

func checkForTiltedSquares(input string, treeRow int, treeCol int, width int, stride int) int {
	totalSquares := 0
	for row := treeRow; row < width; row++ {
		for col := treeCol + 1; col < width; col++ {
			c := input[(row*stride) + col]
			if c == '#'{
				bRow := row - treeRow
				bCol := col - treeCol

				cRow, cCol := treeRow+bCol, treeCol-bRow   // from A
				dRow, dCol := row+bCol, col-bRow               // from B

				
				inBounds := func(r, c int) bool {
 			       return r >= 0 && c >= 0 && r < width && c < width
				}

				if !inBounds(cRow, cCol) || !inBounds(dRow, dCol) {
					continue
				}

				bottomLeft := input[(dRow*stride) + dCol]
				bottomRight := input[(cRow *stride) + cCol]
				if bottomLeft == '#' && bottomRight == '#' {
					totalSquares++
				}
			}
		}
	}
	return totalSquares
}

func part1(input string, width int, stride int) int {
	var totalSquares = 0
	for row := range width {
		for col := range width {
			c := input[(row*stride) + col]
			if c == '#' {
				// tree
				totalSquares += checkForSquares(input, row, col, width, stride)
			}
		}
	}
	return totalSquares
}

func part2(input string, width int, stride int) int {
	var totalSquares = 0
	for row := range width {
		for col := range width {
			c := input[(row*stride) + col]
			if c == '#' {
				// tree
				totalSquares += checkForTiltedSquares(input, row, col, width, stride)
			}
		}
	}
	return totalSquares
}

func main() {
	input := aoc.ReadInput()
	width := strings.IndexByte(input, '\n')
	stride := width + 1

	fmt.Println("Part 1:", part1(input, width, stride))
	fmt.Println("Part 2:", part2(input, width, stride))
}

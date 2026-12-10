package main

import (
	"aoc/internal/aoc"
	"fmt"
	"math/bits"
)

const (
	up    = 1 << 0
	right = 1 << 1
	down  = 1 << 2
	left  = 1 << 3
)

var shapeBits = map[byte]int{
	'|': up | down,    // 0101 = 5
	'-': left | right, // 1010 = 10
	'F': down | right, // 0110 = 6
	'7': down | left,  // 1100 = 12
	'L': up | right,   // 0011 = 3
	'J': up | left,    // 1001 = 9
}

var shapeFromBits = map[int]byte{5: '|', 10: '-', 6: 'F', 12: '7', 3: 'L', 9: 'J'}
var printTime = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

func deduce(grid aoc.Grid) {
	queue := []aoc.Point{}
	for row := range grid.Height {
		for col := range grid.Width {
			if grid.Cells[row][col] == '.' {
				queue = append(queue, aoc.Point{X: col, Y: row})
			}
		}
	}

	for len(queue) > 0 {
		point := queue[0]
		queue = queue[1:]
		if grid.At(point) != '.' {
			continue
		}
		yes, no := yesNo(grid, point)
		var shape byte
		if bits.OnesCount(uint(yes)) == 2 {
			shape = shapeFromBits[yes] // two yes are the shape
		} else if bits.OnesCount(uint(no)) == 2 {
			shape = shapeFromBits[0b1111&^no] // the shape is whatever isn't a no
		} else {
			continue // not enough information yet
		}

		grid.Set(point, shape)
		for _, dir := range aoc.Dirs4 {
			node := point.Add(dir)
			if grid.InBounds(node) && grid.At(node) == '.' {
				queue = append(queue, node)
			}
		}
	}
}

func yesNo(grid aoc.Grid, point aoc.Point) (int, int) {
	yes, no := 0, 0
	for i, dir := range aoc.Dirs4 {
		bit := 1 << i
		node := point.Add(dir)
		// edge or '# -> no |= bit
		if !grid.InBounds(node) || grid.At(node) == '#' {
			no |= bit
			continue
		}
		// '.' -> neither (don't know)
		if grid.At(node) == '.' {
			continue
		}
		opposite := 1 << ((i + 2) % 4)
		if shapeBits[grid.At(node)]&opposite != 0 {
			// a trace pointing back at me -> yes |= bit
			yes |= bit
		} else {
			// a trace not pointing at me  -> no |= bit
			no |= bit
		}
	}
	return yes, no
}

func getPrintTime(grid aoc.Grid) int {
	totalPrintTime := 0

	for row := range grid.Height {
		for col := range grid.Width {
			tile := grid.At(aoc.Point{X: col, Y: row})
			if t, ok := printTime[tile]; ok {
				totalPrintTime += t * (1 + row + 1000*col)
			}
		}
	}
	return totalPrintTime
}

func part1(grid aoc.Grid) int {
	deduce(grid)
	return getPrintTime(grid)
}

func explorePocket(grid aoc.Grid, point aoc.Point, seen aoc.Set[aoc.Point]) []aoc.Point {
	pocket := []aoc.Point{}
	queue := []aoc.Point{point}
	for len(queue) > 0 {
		p := queue[0]
		pocket = append(pocket, p)
		queue = queue[1:]
		for _, dir := range aoc.Dirs4 {
			neighbour := p.Add(dir)
			if seen.Contains(neighbour) || !grid.InBounds(neighbour) || grid.At(neighbour) != '.' {
				continue
			}

			seen.Add(neighbour)
			queue = append(queue, neighbour)
		}
	}
	return pocket
}

func findPockets(grid aoc.Grid) [][]aoc.Point {
	seen := aoc.NewSet[aoc.Point]()
	pockets := [][]aoc.Point{}
	for row := range grid.Height {
		for col := range grid.Width {
			point := aoc.Point{X: col, Y: row}
			if grid.At(point) == '.' && !seen.Contains(point) {
				pocket := explorePocket(grid, point, seen)
				pockets = append(pockets, pocket)
			}
		}
	}
	return pockets
}

func closedCircuitLength(grid aoc.Grid, node aoc.Point) (int, bool) {
	steps := 0
	current := node
	previous := aoc.Point{X: -1, Y: -1} // no real tile has this position

	for {
		if grid.At(current) == '.' {
			return 0, false
		}
		mask := shapeBits[grid.At(current)]
		for i, direction := range aoc.Dirs4 {
			if mask&(1<<i) == 0 {
				continue // this tile has no connection that way
			}
			// direction is one of this tile's two connections
			neighbour := current.Add(direction)
			if neighbour != previous {
				if neighbour == node {
					return steps + 1, true
				}
				previous = current
				current = neighbour
				steps++
				break
			}
		}
	}
}

func makesShortCircuit(grid aoc.Grid, pocket []aoc.Point, total int) bool {
	for _, node := range pocket {
		length, closed := closedCircuitLength(grid, node)
		if closed && length < total {
			return true
		}
	}
	return false
}

func solvePocket(grid aoc.Grid, pocket []aoc.Point, totalWorkableSpots int) [][]byte {
	solutions := [][]byte{}

	var try func(pos int)
	try = func(pos int) {
		if pos == len(pocket) {
			if !makesShortCircuit(grid, pocket, totalWorkableSpots) {
				filling := make([]byte, len(pocket))
				for i, p := range pocket {
					filling[i] = grid.At(p)
				}
				solutions = append(solutions, filling)
			}
			return
		}
		tile := pocket[pos]
		yes, no := yesNo(grid, tile)

		for shape, mask := range shapeBits {
			if mask&no == 0 && mask&yes == yes {
				grid.Set(tile, shape)
				try(pos + 1)
				grid.Set(tile, '.') // Undo before next loop
			}
		}

	}
	try(0)

	return solutions
}

func part2(grid aoc.Grid) int {
	deduce(grid)
	pendingPockets := findPockets(grid)

	totalWorkableSpots := 0
	for row := range grid.Height {
		for col := range grid.Width {
			if grid.Cells[row][col] != '#' {
				totalWorkableSpots++
			}
		}
	}

	for len(pendingPockets) > 0 {
		stillUnknown := [][]aoc.Point{}
		for _, pocket := range pendingPockets {
			solutions := solvePocket(grid, pocket, totalWorkableSpots)
			if len(solutions) == 1 {
				for i, p := range pocket {
					grid.Set(p, solutions[0][i])
				}
			} else {
				stillUnknown = append(stillUnknown, pocket)
			}
		}
		if len(pendingPockets) == len(stillUnknown) {
			panic("Think we're stuck")
		}
		pendingPockets = stillUnknown
	}
	return getPrintTime(grid)
}

func main() {
	input := aoc.ReadInput()
	grid := aoc.ParseGrid(input)
	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid))
}

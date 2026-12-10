package main

import (
	"aoc/internal/aoc"
	"fmt"
	"math"
	"strings"
)

func findRobotsAndShelters(grid aoc.Grid) ([]aoc.Point, []aoc.Point) {
	robots := []aoc.Point{}
	shelters := []aoc.Point{}

	for row := range grid.Height {
		for col := range grid.Width {
			node := aoc.Point{X: col, Y: row}
			if grid.At(node) == 'S' {
				shelters = append(shelters, node)
			}
			if grid.At(node) == '@' {
				robots = append(robots, node)
			}
		}
	}
	return robots, shelters
}

func stepsToReachableShelters(grid aoc.Grid, robot aoc.Point) map[aoc.Point]int {
	reachableShelters := make(map[aoc.Point]int)
	distanceMap := map[aoc.Point]int{robot: 0}
	queue := []aoc.Point{robot}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, dir := range aoc.Dirs4 {
			node := current.Add(dir)
			if _, ok := distanceMap[node]; ok || !grid.InBounds(node) {
				continue
			}

			if grid.At(node) != '#' {
				distanceMap[node] = distanceMap[current] + 1
				if grid.At(node) == 'S' {
					reachableShelters[node] = distanceMap[node]
				}
				queue = append(queue, node)
			}
		}
	}

	return reachableShelters
}

func solveBlock(grid aoc.Grid) int {
	robots, shelters := findRobotsAndShelters(grid)

	distance := make([][]int, len(robots))
	for r, robot := range robots {
		reach := stepsToReachableShelters(grid, robot)
		distance[r] = make([]int, len(shelters))
		for s, shelter := range shelters {
			if d, ok := reach[shelter]; ok {
				distance[r][s] = d
			} else {
				distance[r][s] = math.MaxInt / 2 // unreachable: so large it never wins
			}
		}
	}

	best := math.MaxInt
	used := make([]bool, len(shelters))

	var search func(int, int)
	search = func(rCount int, costSoFar int) {
		if costSoFar >= best {
			return
		}

		if rCount == len(robots) {
			best = min(best, costSoFar)
			return
		}

		for s := range shelters {
			if used[s] {
				continue
			}
			used[s] = true
			search(rCount+1, costSoFar+distance[rCount][s])
			used[s] = false
		}
	}
	search(0, 0)

	return best
}

func part1(grids []aoc.Grid) int {
	total := 1

	for _, grid := range grids {
		total *= solveBlock(grid)
	}
	return total
}

func floodScoreGrid(grid aoc.Grid, shelters []aoc.Point) [][]int {
	queue := append([]aoc.Point{}, shelters...)
	distanceMap := make([][]int, grid.Height)

	for row := range distanceMap {
		distanceMap[row] = make([]int, grid.Width)
		for col := range distanceMap[row] {
			distanceMap[row][col] = -1
		}
	}

	for _, s := range shelters {
		distanceMap[s.Y][s.X] = 0
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, dir := range aoc.Dirs4 {
			node := current.Add(dir)
			if !grid.InBounds(node) || distanceMap[node.Y][node.X] != -1 {
				continue
			}

			if grid.At(node) != '#' {
				distanceMap[node.Y][node.X] = distanceMap[current.Y][current.X] + 1
				queue = append(queue, node)
			}
		}
	}

	return distanceMap
}

func scoredGrid(grid aoc.Grid, shelters []aoc.Point) [][]int {
	scoredGrid := floodScoreGrid(grid, shelters)
	return scoredGrid
}

type state struct {
	positions []aoc.Point
	steps     int
}

func key(item []aoc.Point) string{
	return fmt.Sprint(item)
}

func heuristic(distance [][]int, positions []aoc.Point) int {
	h := 0
	for _, p := range positions {
		h = max(h, distance[p.Y][p.X])
	}
	return h
}

func broadcastSteps(grid aoc.Grid, robots []aoc.Point, distance [][]int) int {
	bestSteps := make(map[string]int)
	
	pq := &aoc.PriorityQueue[state]{}
	pq.Add(state{positions: robots, steps: 0}, heuristic(distance, robots))
	for pq.Len() > 0 {
		current := pq.Next()

		if heuristic(distance, current.positions) == 0 {
			return current.steps
		}
		if current.steps > bestSteps[key(current.positions)] {
			continue
		}

		steps := current.steps + 1
		for _, dir := range aoc.Dirs4 {
			newRobotPositions := []aoc.Point{}
			for _, rPos := range current.positions {
				node := rPos.Add(dir)
				if !grid.InBounds(node) || grid.At(node) == '#' {
					node = rPos
				}
				newRobotPositions = append(newRobotPositions, node)
			}
			nextKey := key(newRobotPositions)
			if _, ok := bestSteps[nextKey]; ok && bestSteps[nextKey] <= steps {
				continue
			}
			bestSteps[nextKey] = steps
			pq.Add(state{positions: newRobotPositions, steps: steps}, steps+heuristic(distance, newRobotPositions))
		}
			
	}
	return 0
}

func part2(grids []aoc.Grid) int {
	total := 1

	for _, grid := range grids {
		robots, shelters := findRobotsAndShelters(grid)
		distance := floodScoreGrid(grid, shelters)
		total *= broadcastSteps(grid, robots, distance)
	}

	return total
}

func main() {
	input := aoc.ReadInput()
	gridStrings := strings.Split(input, "\n\n")
	var grids []aoc.Grid
	for _, gridString := range gridStrings {
		grids = append(grids, aoc.ParseGrid(gridString))
	}
	fmt.Println("Part 1:", part1(grids))
	fmt.Println("Part 2:", part2(grids))
}

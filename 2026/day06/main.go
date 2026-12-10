package main

import (
	"fmt"
	"strings"

	"aoc/internal/aoc"
)

func makeNeighbournMap(lines []string) map[int][]int{
	neighbours := make(map[int][]int) 
	
	for _, instruction := range lines {
		light, connectedCSV, _ := strings.Cut(instruction, "-")
		currentId := aoc.Atoi(light)
		connectedList := strings.Split(connectedCSV, ",")
		ids := make([]int, len(connectedList))
		for i, s := range connectedList {
				connectedLight := aoc.Atoi(s)
				ids[i] = connectedLight
				
			   neighbours[connectedLight] = append(neighbours[connectedLight], currentId)
		}
		neighbours[currentId] = append(neighbours[currentId], ids...)
	}

	return neighbours
}

func getCorners(neighbours map[int][]int) []int {
	var corners []int
	for id, connections := range neighbours {
		if len(connections) == 2 {
			corners = append(corners, id)
		}
	}
	return corners
}

func buildDistanceMap(neighbours map[int][]int, start int) map[int]int {
	distanceMap := map[int]int{start:0}

	queue := []int{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, n := range neighbours[current] {
			if _, ok := distanceMap[n]; !ok {
				distanceMap[n] = distanceMap[current] + 1
				queue = append(queue, n)
			}
		}

	}
	return distanceMap
}

func part1(lines []string) int {
	neighbours := makeNeighbournMap(lines)
	corners := getCorners(neighbours)

	first := buildDistanceMap(neighbours, corners[0])
	second := buildDistanceMap(neighbours, corners[1])
	third := buildDistanceMap(neighbours, corners[2])
	fourth := buildDistanceMap(neighbours, corners[3])

	for id, distance := range first {
		if distance == second[id] && 
		distance == third[id] && 
		distance == fourth[id] {
			return id
		}
	}
	panic("no middle found")
}

func layout(neighbours map[int][]int) map[int]aoc.Point {
        corners := getCorners(neighbours)

        edge := 0
        for edge*edge < len(neighbours) {
                edge++
        }
        edge-- // a 41-wide grid has sides 40 steps long

        c0 := corners[0]
        dist0 := buildDistanceMap(neighbours, c0)

        var c1 int
        for _, c := range corners[1:] {
                if dist0[c] == edge { // adjacent corner
                        c1 = c
                        break
                }
        }
        dist1 := buildDistanceMap(neighbours, c1)

        positions := make(map[int]aoc.Point, len(neighbours))
        for id := range neighbours {
                d0, d1 := dist0[id], dist1[id]
                positions[id] = aoc.Point{X: (d0 - d1 + edge) / 2, Y: (d0 + d1 - edge) / 2}
        }
        return positions
}

var orientations = []func(p aoc.Point) aoc.Point{
        func(p aoc.Point) aoc.Point { return aoc.Point{X: p.X, Y: p.Y} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.Y, Y: p.X} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.X, Y: -p.Y} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: p.Y, Y: -p.X} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.X, Y: p.Y} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: -p.Y, Y: -p.X} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: p.X, Y: -p.Y} },
        func(p aoc.Point) aoc.Point { return aoc.Point{X: p.Y, Y: p.X} },
}

func part2(lines []string) aoc.Point {
        pos := layout(makeNeighbournMap(lines))
        targets := map[int]aoc.Point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}

        for _, turn := range orientations {
                t1 := turn(pos[1])
                shift := aoc.Point{X: targets[1].X - t1.X, Y: targets[1].Y - t1.Y}

                if turn(pos[2]).Add(shift) == targets[2] &&
                        turn(pos[3]).Add(shift) == targets[3] {
                        return turn(pos[2026]).Add(shift)
                }
        }
        panic("no orientation matched")
}

func main() {
	input := aoc.ReadInput()
	lines := strings.Split(input, "\n")
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

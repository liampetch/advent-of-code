package main

import (
	"aoc/internal/aoc"
	"fmt"
	"math"
	"strings"
)

type instruction struct {
	kind  string
	point aoc.Point
	refs  []string
}

func pointFromString(pointString string) aoc.Point {
	coords := strings.Split(pointString, ",")
	return aoc.Point{X: aoc.Atoi(coords[0]), Y: aoc.Atoi(coords[1])}
}

func parseInstruction(fields []string) instruction {
	switch fields[2] {
	case "between":
		// "Z is between X and Y" → fields: [Z is between X and Y]
		return instruction{kind: "between", refs: []string{fields[3], fields[5]}}
	case "at":
		// "A is at 10606,13707" → coords are fields[3]
		return instruction{kind: "at", point: pointFromString(fields[3])}
	default:
		// "B is +17,-161 from A" → offset is fields[2], ref is fields[4]
		return instruction{kind: "from", point: pointFromString(fields[2]), refs: []string{fields[4]}}
	}
}

var instructions map[string]instruction

func resolve(location string) aoc.Point {
	instruction := instructions[location]
	switch instruction.kind {
	case "between":
		pointA := resolve(instruction.refs[0])
		pointB := resolve(instruction.refs[1])
		return aoc.Point{X: (pointA.X + pointB.X) / 2, Y: (pointA.Y + pointB.Y) / 2}
	case "at":
		return instruction.point
	case "from":
		base := resolve(instruction.refs[0])
		return base.Add(instruction.point)
	}
	panic("Switch encountered an unknown instruction type")
}

func part1(lines []string) string {
	instructions = make(map[string]instruction, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		name := fields[0]
		instructions[name] = parseInstruction(fields)
	}

	point := resolve("SHOVEL")

	return fmt.Sprintf("%d,%d", point.X, point.Y)
}

type equation struct {
	coef  map[string]float64
	value [2]float64
}

func parseInstructionToEquation(fields []string) equation {
	switch fields[2] {
	case "between":
		coef := map[string]float64{}
		coef[fields[0]] += 2
		coef[fields[3]] -= 1
		coef[fields[5]] -= 1
		return equation{coef: coef, value: [2]float64{0, 0}}
	case "at":
		p := pointFromString(fields[3])
		return equation{
			coef:  map[string]float64{fields[0]: 1},
			value: [2]float64{float64(p.X), float64(p.Y)},
		}
	default:
		p := pointFromString(fields[2])
		coef := map[string]float64{}
		coef[fields[0]] += 1
		coef[fields[4]] -= 1
		return equation{coef: coef, value: [2]float64{float64(p.X), float64(p.Y)}}
	}
}

func eliminate(target *equation, pivot equation, name string) {
	factor := target.coef[name] / pivot.coef[name]
	for location, c := range pivot.coef {
		target.coef[location] -= factor * c
		if math.Abs(target.coef[location]) < 1e-9 {
			delete(target.coef, location)
		}
	}
	target.value[0] -= factor * pivot.value[0]
	target.value[1] -= factor * pivot.value[1]
}

func part2(lines []string) string {
	var equations []equation
	for _, line := range lines {
		equations = append(equations, parseInstructionToEquation(strings.Fields(line)))
	}

	for i := range equations {
		var name string
		for location := range equations[i].coef {
			name = location
			break
		}
		if name == "" {
			continue
		}

		for j := range equations {
			if j == i {
				continue
			}
			if _, ok := equations[j].coef[name]; ok {
				eliminate(&equations[j], equations[i], name)
			}
		}
	}

	for _, eq := range equations {
		if c, ok := eq.coef["X"]; ok && len(eq.coef) == 1 {
			x := int(math.Round(eq.value[0] / c))
			y := int(math.Round(eq.value[1] / c))
			return fmt.Sprintf("%d,%d", x, y)
		}
	}
	panic("X could not be determined")
}

func main() {
	input := aoc.ReadInput()
	lines := strings.Split(input, "\n")
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

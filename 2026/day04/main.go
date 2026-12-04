package main

import (
	"aoc/internal/aoc"
	"fmt"
	"strings"
)

func findColourLocations(barcode string) map[byte][]int {
	positions := make(map[byte][]int)
	for i := 0; i < len(barcode); i++ {
        c := barcode[i]
        if c == '?' {
			continue
        }
        positions[c] = append(positions[c], i)
	}
	return positions
}

func clashes(positions map[byte][]int, patternLength int) bool {
	for colourA, listA := range positions {
		for colourB, listB := range positions {
			if colourA == colourB {
				continue
			}
			for _, positionA := range listA {
				for _, positionB := range listB {
					if (positionA-positionB)%patternLength == 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

func part1(input []string) int {
	total := 0
	for _, barcode := range input {
		positions := findColourLocations(barcode)
		for patternLength := 1; patternLength <= len(barcode); patternLength++ {
			if !clashes(positions, patternLength) {
				total += patternLength
				break
			}
		}
	}
	return total
}

func part2(input string) int {
	barcode := strings.ReplaceAll(input, "\n", "")
	positions := findColourLocations(barcode)
		for patternLength := 1; patternLength <= len(barcode); patternLength++ {
			if !clashes(positions, patternLength) {
				return patternLength
			}
		}
	return 0
}

func main() {
	input := aoc.ReadInput()
	lines := strings.Split(input, "\n")
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(input))
}

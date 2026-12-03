package main

import (
	"fmt"

	"aoc/internal/aoc"
)

func countLetters(input string) (map[rune]int) {
	counts := make(map[rune]int)

	for _, c := range input {
		counts[c]++
	}

	return counts
}

func navigate(target byte, startingPosition int) (int, int){
	var worldMap = "roygbv"
	var n = len(worldMap)
	var currentPosition = startingPosition
	var moves = 0

	for {
		currentPosition++
		if currentPosition >= n {
			currentPosition = 0
		}
		moves++
		if worldMap[currentPosition] == target {
			break
		}
	}

	return currentPosition, moves
}

func part1(input string) int {
	var currentPosition = 0
	var moves = 0
	var totalMoves = 0

	for _, c := range input {
		currentPosition, moves = navigate(byte(c), currentPosition)
		totalMoves += moves
	}
	return totalMoves
}

func part2(input string) int {
	var counts = countLetters(input)
	var worldMapSortedByRedStart = "rvbgyo"
	var currentPosition = 0
	var moves = 0
	var totalMoves = 0

	for _, c := range worldMapSortedByRedStart {
		for range counts[c] {
			currentPosition, moves = navigate(byte(c), currentPosition)
			totalMoves += moves
		}
	}

	return totalMoves
}

func main() {
	input := aoc.ReadInput()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

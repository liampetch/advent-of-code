package main

import (
	"fmt"
)

func part1(seed string, start int, length int) string {
	var scratch = []byte(seed)
	for step := 1; len(scratch) < start + length; step++ {
		high := 2*step - 2
		low := step-1
		for i := high; i >= low; i-- {
			scratch = append(scratch, scratch[i])
		} 
	}
	return string(scratch[start:start+length])
}

func lengthAfter(seedLen int, steps int) int {
	return seedLen + steps*(steps+1)/2
}

func findStepForPosition(seed string, position int) int{
	low, high := 0, 1<<31
	for low < high {
		mid := (low + high) / 2
		if lengthAfter(len(seed), mid) > position {
			high = mid
		} else {
			low = mid + 1
		}
	}

	return low
}

func letterAt(seed string, position int) byte {
	for position >= len(seed) {
		step := findStepForPosition(seed, position)

		stepStartedWritingAt := lengthAfter(len(seed), step-1)
		howFarIn := position - stepStartedWritingAt

		firstCopied := step - 1
		lastCopied := firstCopied + step - 1

		position = lastCopied - howFarIn
	}
	return seed[position]
}

func part2(seed string, start int, length int) string {

	pass := make([]byte, 0, length);
	for i := start; i < start+length; i++ {
		char := byte(letterAt(seed, i))
		pass = append(pass, char)
	}
	

	return string(pass)
}

func main() {
	seed := "kjfvqbtp"
	passwordStart := 1506 - 1
	passwordLength := 16
	fmt.Println("Part 1:", part1(seed, passwordStart, passwordLength))
	fmt.Println("Part 2:", part2(seed, passwordStart + 100000000000000, passwordLength))
}

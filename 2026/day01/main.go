package main

import (
	"bufio"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aoc/internal/aoc"
)

type item struct {
	val   int
	count int
}

func countNumbers(rawInput string) (map[int]int, error) {
	counts := make(map[int]int)
	scanner := bufio.NewScanner(strings.NewReader(rawInput))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("Invalid number %q: %w", line, err)
		}

		counts[num]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return counts, nil
}

func rank(counts map[int]int, n int, compare func(a, b item) int) []int {
	items := make([]item, 0, len(counts))
	for v, c := range counts {
		items = append(items, item{v, c})
	}
	slices.SortFunc(items, compare)

	res := make([]int, 0, n)
	for _, it := range items[:min(n, len(items))] {
		res = append(res, it.val)
	}
	return res
}

func mostCommon(a, b item) int {
	return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.val, b.val))
}

func leastCommon(a, b item) int {
	return cmp.Or(cmp.Compare(a.count, b.count), cmp.Compare(a.val, b.val))
}

func product(nums []int) int {
	p := 1
	for _, n := range nums {
		p *= n
	}
	return p
}

func part1(rawInput string) int {
	counts, err := countNumbers(rawInput)
	if err != nil {
		panic(err)
	}

	top3 := rank(counts, 3, mostCommon)
	fmt.Printf("Top 3: %v | Product: %d\n", top3, product(top3))
	return product(top3)
}

func part2(rawInput string) int {
	counts, err := countNumbers(rawInput)
	if err != nil {
		panic(err)
	}

	bottom3 := rank(counts, 3, leastCommon)
	fmt.Printf("Bottom 3: %v | Product: %d\n", bottom3, product(bottom3))
	return product(bottom3)
}

func main() {
	input := aoc.ReadInput()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

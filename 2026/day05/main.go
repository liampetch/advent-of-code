package main

import (
	"aoc/internal/aoc"
	"fmt"
	"strings"
)

var display int = 0;

func toOctal() {
	display = aoc.Atoi(fmt.Sprintf("%o", display))
}

func bkspc() {
	newDisplay := fmt.Sprintf("%d", display)
	newDisplay = newDisplay[:len(newDisplay)-1]
	if len(newDisplay) == 0 {
		display = 0
	} else {
		display = aoc.Atoi(newDisplay)
	}
}

func multiply(product int) {
	display = display * product
}

func divide(product int) {
	display = display / product
}

func replace(target string, to string) {
	current := fmt.Sprintf("%d", display)
	current = strings.Replace(current, target, to, -1)
	display = aoc.Atoi(current)
}

func appendDigits(number string) {
	current := fmt.Sprintf("%d", display)
	current += number
	display = aoc.Atoi(current)
}

func parseButton(token string) {
	name := strings.Trim(token, "[]")
	switch {
		case name == "oct":
			toOctal()
		case name == "bksp":
			bkspc()
		case strings.HasPrefix(name, "*"):
			multiply(aoc.Atoi(name[1:]))
		case strings.HasPrefix(name, "/"):
			divide(aoc.Atoi(name[1:]))
		case strings.Contains(name, "->"):
			from, to, _ := strings.Cut(name, "->")
			replace(from, to)
        default:
			appendDigits(name)
	}
}

func part1(buttons []string) int {
	seen := make(map[int]bool)
	for _, first := range buttons {
		for _, second := range buttons {
			for _, third := range buttons {
				parseButton(first)
				seen[display] = true
				parseButton(second)
				seen[display] = true
				parseButton(third)
				seen[display] = true
				display = 0
			}	
		}
	}
	total := 0
	for v := range seen {
		total += v
	}
	return total
}

func part2(buttons []string) int {
	display = 0

	queue := []int{0}
	seen := aoc.NewSet(0)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			display = current
			parseButton(button)
			if !seen.Contains(display) && display <= 9999 {
				queue = append(queue, display)
				seen.Add(display)
			}
		}

	}
	total := 0
	for v := range seen {
		total += v
	}
	return total
}

func main() {
	input := aoc.ReadInput()
	buttons := strings.Split(input, " ")
	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}

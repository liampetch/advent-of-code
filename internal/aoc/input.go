package aoc

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// ReadInput returns the contents of input.txt from the calling file's
// directory, so `go run ./2026/day01` works from the repo root.
func ReadInput() string {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("aoc: unable to locate caller")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "input.txt"))
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(data), "\n")
}

func Lines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// Blocks splits input on blank lines.
func Blocks(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n\n")
}

var intRe = regexp.MustCompile(`-?\d+`)

// Ints extracts every integer in s, ignoring surrounding text.
func Ints(s string) []int {
	matches := intRe.FindAllString(s, -1)
	out := make([]int, len(matches))
	for i, m := range matches {
		out[i] = Atoi(m)
	}
	return out
}

func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

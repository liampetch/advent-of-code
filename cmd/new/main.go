// Command new scaffolds a day's solution and downloads its puzzle input.
//
//	go run ./cmd/new [year] [day]
//
// Year and day default to today's puzzle (AoC unlocks at midnight US Eastern).
// Input is fetched when a session cookie is available via $AOC_SESSION or a
// .aoc-session file in the repo root.
package main

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed templates/*.tmpl
var templates embed.FS

func main() {
	year, day, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/new [year] [day]")
		os.Exit(2)
	}

	dir := filepath.Join(strconv.Itoa(year), fmt.Sprintf("day%02d", day))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}

	if err := writeTemplate(dir, "main.go"); err != nil {
		fail(err)
	}

	if err := fetchInput(dir, year, day); err != nil {
		fmt.Fprintln(os.Stderr, "input:", err)
		touch(filepath.Join(dir, "input.txt"))
	}

	fmt.Printf("\nReady: https://adventofcode.com/%d/day/%d\n", year, day)
	fmt.Printf("  go run ./%s\n", dir)
}

func parseArgs(args []string) (year, day int, err error) {
	now := time.Now().In(time.FixedZone("EST", -5*60*60))
	year, day = now.Year(), now.Day()

	switch len(args) {
	case 0:
		if now.Month() != time.December {
			return 0, 0, errors.New("not December; pass year and day explicitly")
		}
	case 1:
		day, err = strconv.Atoi(args[0])
	case 2:
		if year, err = strconv.Atoi(args[0]); err == nil {
			day, err = strconv.Atoi(args[1])
		}
	default:
		return 0, 0, errors.New("too many arguments")
	}
	if err != nil {
		return 0, 0, err
	}
	if day < 1 || day > 25 {
		return 0, 0, fmt.Errorf("day %d out of range", day)
	}
	return year, day, nil
}

func writeTemplate(dir, name string) error {
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		fmt.Println("exists  ", path)
		return nil
	}
	src, err := templates.ReadFile("templates/" + name + ".tmpl")
	if err != nil {
		return err
	}
	fmt.Println("created ", path)
	return os.WriteFile(path, src, 0o644)
}

func fetchInput(dir string, year, day int) error {
	path := filepath.Join(dir, "input.txt")
	if info, err := os.Stat(path); err == nil && info.Size() > 0 {
		fmt.Println("exists  ", path)
		return nil
	}

	session := sessionCookie()
	if session == "" {
		return errors.New("no session cookie ($AOC_SESSION or .aoc-session); paste input manually")
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	req.Header.Set("User-Agent", userAgent())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	fmt.Println("fetched ", path)
	return os.WriteFile(path, body, 0o644)
}

func sessionCookie() string {
	if s := os.Getenv("AOC_SESSION"); s != "" {
		return strings.TrimSpace(s)
	}
	data, err := os.ReadFile(".aoc-session")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// AoC asks automated tools to identify themselves; set $AOC_USER_AGENT to
// include your own contact details (e.g. a repo URL or email).
func userAgent() string {
	if ua := os.Getenv("AOC_USER_AGENT"); ua != "" {
		return ua
	}
	return "aoc-go-scaffold"
}

func touch(path string) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		_ = os.WriteFile(path, nil, 0o644)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

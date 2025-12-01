package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"cruiz.fr/aoc/common"
)

// Initial position of the dial arrow
// Range is 0-99
const dialStart = 50

var sessionCookie string

type Rotation struct {
	Clicks    int
	Direction rune
}

func Resolve(input string, rotate func(Rotation, int) (int, int)) (int, error) {
	var ans int
	dial := dialStart

	// Download input
	client := &http.Client{}
	req, err := http.NewRequest("GET", input, nil)
	if err != nil {
		err = fmt.Errorf("failed to create request: %v", err)
		return ans, err
	}

	req.AddCookie(&http.Cookie{Name: "session", Value: sessionCookie})
	res, err := client.Do(req)
	if err != nil {
		err = fmt.Errorf("failed to execute request: %v", err)
		return ans, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return 0, fmt.Errorf("unexpected status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	// Process each rotation instruction
	reader := bufio.NewReader(res.Body)
	for {
		line, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			err = fmt.Errorf("failed to read line: %v", err)
			return ans, err
		}

		var rotation Rotation
		_, err = fmt.Sscanf(line, "%c%d", &rotation.Direction, &rotation.Clicks)
		if err != nil {
			err = fmt.Errorf("failed to parse line: %v", err)
			return ans, err
		}

		acc, d := rotate(rotation, dial)

		dial = d
		ans += acc
	}

	return ans, nil
}

func part1(rotation Rotation, dial int) (int, int) {
	var ans int

	if rotation.Direction == 'L' {
		dial = (dial - rotation.Clicks + 100) % 100
	} else if rotation.Direction == 'R' {
		dial = (dial + rotation.Clicks) % 100
	}

	// Count how many times the arrow hits zero
	if dial == 0 {
		ans++
	}

	return ans, dial
}

func part2(rotation Rotation, dial int) (int, int) {
	var ans int

	// Compute number of times dial equals 0 during the rotation (including at the end)
	clicks := rotation.Clicks

	if rotation.Direction == 'R' {
		// We need k in 1..clicks such that (dial + k) % 100 == 0
		// target = k % 100 == (100 - dial) % 100
		target := (100 - dial) % 100
		firstK := target
		if firstK == 0 {
			firstK = 100
		}
		if clicks >= firstK {
			ans = 1 + (clicks-firstK)/100
		}
		dial = (dial + clicks) % 100
	} else if rotation.Direction == 'L' {
		// We need k in 1..clicks such that (dial - k) % 100 == 0
		// target = k % 100 == dial % 100
		target := dial % 100
		firstK := target
		if firstK == 0 {
			firstK = 100
		}
		if clicks >= firstK {
			ans = 1 + (clicks-firstK)/100
		}
		dial = (dial - (clicks % 100) + 100) % 100
	}

	return ans, dial
}

func main() {
	sessionCookie, _ = common.GetSessionCookie()

	res, err := Resolve("https://adventofcode.com/2025/day/1/input", part2)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("\033[34m")
	fmt.Printf("Answer: %d\n", res)
	fmt.Printf("\033[0m\n")
}

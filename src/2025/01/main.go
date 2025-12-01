package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"

	"cruiz.fr/aoc/common"
)

func part1() {
	// Initial position of the dial arrow
	// Range is 0-99
	dialArrow := 50
	ZeroCount := 0
	type Rotation struct {
		Clicks    uint16
		Direction rune
	}

	// Read session cookie from .env file
	sessionCookie, err := common.GetSessionCookie()
	if err != nil {
		fmt.Printf("failed to get session cookie: %v\n", err)
		return
	}

	// Download input
	client := &http.Client{}
	req, err := http.NewRequest("GET", "https://adventofcode.com/2025/day/1/input", nil)
	if err != nil {
		fmt.Printf("failed to create request: %v\n", err)
		return
	}

	req.AddCookie(&http.Cookie{Name: "session", Value: sessionCookie})
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(res.Body)

	// Process each rotation instruction
	reader := bufio.NewReader(res.Body)
	for {
		line, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			fmt.Printf("failed to read line: %v\n", err)
			return
		}

		var rotation Rotation
		_, err = fmt.Sscanf(line, "%c%d", &rotation.Direction, &rotation.Clicks)
		if err != nil {
			fmt.Printf("failed to parse rotation: %v\n", err)
			return
		}

		fmt.Printf("Rotation: %c %d\n", rotation.Direction, rotation.Clicks)
		fmt.Println("Arrow before rotation:", dialArrow)
		if rotation.Direction == 'L' {
			dialArrow = (dialArrow - int(rotation.Clicks) + 100) % 100
		} else if rotation.Direction == 'R' {
			dialArrow = (dialArrow + int(rotation.Clicks)) % 100
		}

		// Count how many times the arrow hits zero
		if dialArrow == 0 {
			ZeroCount++
			fmt.Println("Arrow is at zero! Count:", ZeroCount)
		} else {
			fmt.Println("Arrow after rotation:", dialArrow)
		}
	}

	fmt.Printf("Final position of the dial arrow: %d\n", dialArrow)

	fmt.Printf("\033[34m")
	fmt.Printf("Number of times arrow hit zero: %d\n", ZeroCount)
	fmt.Printf("\033[0m")
}

func main() {
	part1()
}

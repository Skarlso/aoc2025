package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run part1/main.go [file]")
		os.Exit(1)
	}
	file := os.Args[1]

	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	max := 100
	times := 0
	current := 50
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		dir := line[0]
		rest := line[1:]
		steps, err := strconv.Atoi(rest)
		if err != nil {
			fmt.Println("Error parsing steps:", err)
			os.Exit(1)
		}

		prev := current
		var during int
		switch dir {
		case 'R':
			during = (prev + steps) / max
			current = mod(prev+steps, max)
			if current == 0 && during > 0 {
				during--
			}
		case 'L':
			if prev == 0 {
				during = steps / max
			} else if steps < prev {
				during = 0
			} else {
				during = 1 + (steps-prev)/max
			}
			current = mod(prev-steps, max)
			if current == 0 && during > 0 {
				during--
			}
		default:
			fmt.Println("Invalid direction:", string(dir))
			os.Exit(1)
		}

		times += during
		if current == 0 {
			times++
		}
	}

	fmt.Printf("The dial passed 0 a total of %d times\n", times)
}

func mod(d, m int) int {
	var res int = d % m
	if (res < 0 && m > 0) || (res > 0 && m < 0) {
		return res + m
	}
	return res
}

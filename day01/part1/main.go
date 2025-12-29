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

	content, _ := os.ReadFile(file)

	max := 100
	times := 0
	current := 50
	split := strings.Split(string(content), "\n")
	for _, l := range split {
		rest := l[1:]
		steps, _ := strconv.Atoi(rest)
		// fmt.Println("Processing:", l, "Steps:", steps)

		switch {
		case l[0] == 'L':
			current = mod(current-steps, max)
		case l[0] == 'R':
			current = mod(current+steps, max)
		}

		// fmt.Println("Current position:", current)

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

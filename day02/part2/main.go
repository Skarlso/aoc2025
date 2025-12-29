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
	sum := 0
	for r := range strings.SplitSeq(string(content), ",") {
		var min, max int
		fmt.Sscanf(r, "%d-%d", &min, &max)
		// fmt.Printf("Min: %d, Max: %d\n", min, max)

		for i := min; i <= max; i++ {
			// fmt.Printf("  Number: %d\n", i)
			num := strconv.Itoa(i)
			if hasRepeatingSequence(num) {
				sum += i
			}
		}
	}

	fmt.Printf("Sum: %d\n", sum)
}

func consistsOfRepeatingSequence(s string, length int) bool {
	if len(s)%length != 0 {
		return false
	}
	pattern := s[:length]
	for i := 0; i < len(s); i += length {
		if s[i:i+length] != pattern {
			return false
		}
	}
	return true
}

func hasRepeatingSequence(s string) bool {
	for length := 1; length <= len(s)/2; length++ {
		if consistsOfRepeatingSequence(s, length) {
			return true
		}
	}
	return false
}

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
			if len(num)%2 != 0 {
				continue
			}
			isInvalid := false
			if num[:len(num)/2] != num[len(num)/2:] {
				isInvalid = true
			}
			if !isInvalid {
				fmt.Printf("    Valid: %d\n", i)
				sum += i
			}
		}
		// var aStart, aEnd, bStart, bEnd int
		// fmt.Sscanf(split[0], "%d-%d", &aStart, &aEnd)
		// fmt.Sscanf(split[1], "%d-%d", &bStart, &bEnd)

		// if (aStart <= bStart && aEnd >= bEnd) || (bStart <= aStart && bEnd >= aEnd) {
		// fmt.Printf("Full overlap: %s\n", r)
		// }
	}

	fmt.Printf("Sum: %d\n", sum)
}

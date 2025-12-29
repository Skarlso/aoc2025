package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run part1/main.go [file]")
		os.Exit(1)
	}
	file := os.Args[1]

	content, _ := os.ReadFile(file)
	numbers := make([]string, 0)
	for _, l := range strings.Split(string(content), "\n") {
		numbers = append(numbers, l)
	}

	// 9294 -> the second 94 is the highest pair. I feel like I need two pointers.
	// Maybe store all numbers in a map
	// fmt.Println("numbers: ", numbers)
	var sum int
	for _, n := range numbers {
		var max int
		for i := 0; i < len(n); i++ {
			for j := i + 1; j < len(n); j++ {
				combined := string(n[i]) + string(n[j])
				// fmt.Println("combined: ", string(combined))
				num := 0
				fmt.Sscanf(string(combined), "%d", &num)
				if num > max {
					max = num
				}
			}
		}
		sum += max
	}

	fmt.Println("sum: ", sum)
}

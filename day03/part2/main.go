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
	numbers := make([]string, 0)
	for _, l := range strings.Split(string(content), "\n") {
		numbers = append(numbers, l)
	}

	var sum int
	for _, n := range numbers {
		sum += largestTwelveDigitNumber(n)
	}

	fmt.Println("sum: ", sum)
}

func largestTwelveDigitNumber(number string) int {
	const targetLength = 12
	result := ""
	start := 0

	for k := 0; k < targetLength; k++ {
		digitsNeeded := targetLength - k - 1    // How many more digits after this one
		searchEnd := len(number) - digitsNeeded // Last position we can search

		// Find the maximum digit in the valid search range
		maxDigit := byte('0')
		maxIndex := start
		for i := start; i < searchEnd; i++ {
			if number[i] > maxDigit {
				maxDigit = number[i]
				maxIndex = i
			}
		}

		result += string(maxDigit)
		start = maxIndex + 1 // Move past the digit we just picked
	}

	n, _ := strconv.Atoi(result)
	return n
}

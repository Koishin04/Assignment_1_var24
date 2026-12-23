package main

import (
	"fmt"
	"github.com/Koishin04/ap1-assignment1/task1/isbn"
)

func main() {
	numbers := []string{
		"0306406152",
		"0-306-40615-2",
		"0306406153",
		"123456789X",
		"123456789x",
		"12345X7890",
		"030640615",
	}

	for _, number := range numbers {
		status := "invalid"
		if isbn.Valid10(number) {
			status = "valid"
		}
		fmt.Printf("%-15s %s\n", number, status)
	}

	for _, input := range []string{"030640615", "123456789", "12345678a"} {
		digit, ok := isbn.CheckDigit(input)
		if ok {
			fmt.Printf("check digit for %s is %c\n", input, digit)
		} else {
			fmt.Printf("check digit for %s: invalid input\n", input)
		}
	}
}
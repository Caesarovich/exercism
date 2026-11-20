package isbnverifier

import (
	"strconv"
	"strings"
)

func ChechISBN(isbn []int) bool {
	if len(isbn) != 10 {
		return false
	}
	total := 0

	for i, digit := range isbn {
		total += (10 - i) * digit
	}

	return total%11 == 0
}

func IsValidISBN(isbn string) bool {
	digits := strings.Split(
		strings.ReplaceAll(isbn, "-", ""),
		"",
	)
	if len(digits) != 10 {
		return false
	}
	numbers := make([]int, 0, len(digits))
	for i, digit := range digits {
		if i == 9 && digit == "X" {
			numbers = append(numbers, 10)
			continue
		}
		num, err := strconv.Atoi(digit)
		if err != nil {
			return false
		}
		numbers = append(numbers, num)
	}
	return ChechISBN(numbers)
}

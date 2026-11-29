package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrDivideByZero = errors.New("division by zero is not allowed")
	ErrNegativeSqrt = errors.New("cannot compute square root of a negative number")
	ErrEmptyInput   = errors.New("input string cannot be empty")
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

func squareRoot(n float64) (float64, error) {
	if n < 0 {
		return 0, ErrNegativeSqrt
	}
	return math.Sqrt(n), nil
}

func parseNumber(raw string) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, ErrEmptyInput
	}
	value, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q: %w", trimmed, err)
	}
	return value, nil
}

func main() {
	fmt.Println("=== Lab 4 Exp 7: Error Handling & Unit Testing in Go ===")

	if res, err := divide(24, 6); err != nil {
		fmt.Println("Divide error:", err)
	} else {
		fmt.Printf("divide(24, 6) = %.2f\n", res)
	}

	if res, err := squareRoot(49); err != nil {
		fmt.Println("SquareRoot error:", err)
	} else {
		fmt.Printf("squareRoot(49) = %.2f\n", res)
	}

	if val, err := parseNumber("402"); err != nil {
		fmt.Println("Parse error:", err)
	} else {
		fmt.Printf("parseNumber(\"402\") = %d\n", val)
	}

	fmt.Println("\nDemonstrating error cases:")
	if _, err := divide(15, 0); err != nil {
		fmt.Println("divide(15, 0) ->", err)
	}
	if _, err := squareRoot(-9); err != nil {
		fmt.Println("squareRoot(-9) ->", err)
	}
	if _, err := parseNumber("   "); err != nil {
		fmt.Println("parseNumber(\"   \") ->", err)
	}
	if _, err := parseNumber("abc"); err != nil {
		fmt.Println("parseNumber(\"abc\") ->", err)
	}
}

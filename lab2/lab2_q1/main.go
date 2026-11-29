package main

import (
	"fmt"
	"lab2_q1/mathutil"
	"lab2_q1/strop"
)

func main() {
	sample := "New Age Programming"

	fmt.Println("=== Lab 2 Q1: Custom Go Packages ===")
	fmt.Println("\n-- String Utilities (strop) --")
	fmt.Println("Original String :", sample)
	fmt.Println("Reversed String :", strop.Reverse(sample))
	fmt.Println("Vowel Count     :", strop.CountVowels(sample))

	fmt.Println("\n-- Math Utilities (mathutil) --")
	fmt.Println("Add(14, 28)     :", mathutil.Add(14, 28))
	fmt.Println("Factorial(6)    :", mathutil.Factorial(6))
	fmt.Println("Power(3, 4)     :", mathutil.Power(3, 4))
}

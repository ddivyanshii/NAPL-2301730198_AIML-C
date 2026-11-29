package main

import "fmt"

type Student struct {
	Name   string
	RollNo string
	Age    int
	Marks  float64
}

func addBonus(target *int, delta int) {
	if target != nil {
		*target += delta
	}
}

func main() {
	fmt.Println("=== Lab 3 Exp 5: Pointers & Dynamic Struct Allocation ===")

	score := 25
	scorePtr := &score

	fmt.Println("\n--- 1. Pointer Referencing & Dereferencing ---")
	fmt.Println("Original score           :", score)
	fmt.Println("Memory address (&score)  :", scorePtr)
	fmt.Println("Dereferenced (*scorePtr) :", *scorePtr)

	*scorePtr = 40
	fmt.Println("Score after *scorePtr=40 :", score)

	fmt.Println("\n--- 2. Modifying Value via Function Pointer Parameter ---")
	basePoints := 60
	fmt.Println("Before addBonus :", basePoints)
	addBonus(&basePoints, 15)
	fmt.Println("After addBonus  :", basePoints)

	fmt.Println("\n--- 3. Struct Allocation with new() ---")
	student := new(Student)
	student.Name = "Divyanshi"
	student.RollNo = "2301730198"
	student.Age = 21
	student.Marks = 88.5

	fmt.Printf("Initial Student : %+v\n", *student)

	student.Age = 22
	student.Marks = 93.0
	fmt.Printf("Updated Student : Name=%s, RollNo=%s, Age=%d, Marks=%.1f\n",
		student.Name, student.RollNo, student.Age, student.Marks)
}

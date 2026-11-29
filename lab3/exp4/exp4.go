package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Person struct {
	Name   string
	Age    int
	Job    string
	Salary float64
}

func readTrimmedLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func (p *Person) Read(reader *bufio.Reader) {
	p.Name = readTrimmedLine(reader, "Enter Name: ")

	for {
		rawAge := readTrimmedLine(reader, "Enter Age: ")
		age, err := strconv.Atoi(rawAge)
		if err != nil || age <= 0 {
			fmt.Println("Please enter a valid positive integer for age.")
			continue
		}
		p.Age = age
		break
	}

	p.Job = readTrimmedLine(reader, "Enter Job Title: ")

	for {
		rawSalary := readTrimmedLine(reader, "Enter Salary: ")
		salary, err := strconv.ParseFloat(rawSalary, 64)
		if err != nil || salary < 0 {
			fmt.Println("Please enter a valid non-negative salary.")
			continue
		}
		p.Salary = salary
		break
	}
}

func (p Person) Display() {
	fmt.Println("--------------------------------")
	fmt.Printf("Name   : %s\n", p.Name)
	fmt.Printf("Age    : %d\n", p.Age)
	fmt.Printf("Job    : %s\n", p.Job)
	fmt.Printf("Salary : %.2f\n", p.Salary)
	fmt.Println("--------------------------------")
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var first, second Person

	fmt.Println("=== Lab 3 Exp 4: Structs and Methods in Go ===")

	fmt.Println("\nEnter details for Person 1:")
	first.Read(reader)
	fmt.Println("\nPerson 1 Details:")
	first.Display()

	fmt.Println("\nEnter details for Person 2:")
	second.Read(reader)
	fmt.Println("\nPerson 2 Details:")
	second.Display()
}

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

func computeSquare(n int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("[Worker: Square] started")
	out <- fmt.Sprintf("Square of %d = %d", n, n*n)
	fmt.Println("[Worker: Square] finished")
}

func computeCube(n int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("[Worker: Cube] started")
	out <- fmt.Sprintf("Cube of %d = %d", n, n*n*n)
	fmt.Println("[Worker: Cube] finished")
}

func computeFibonacci(count int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("[Worker: Fibonacci] started")

	seq := make([]string, 0, count)
	a, b := 0, 1
	for i := 0; i < count; i++ {
		seq = append(seq, strconv.Itoa(a))
		a, b = b, a+b
	}

	out <- fmt.Sprintf("First %d Fibonacci numbers: %s", count, strings.Join(seq, ", "))
	fmt.Println("[Worker: Fibonacci] finished")
}

func main() {
	fmt.Println("=== Lab 4 Exp 6: Goroutines, Channels & WaitGroup ===")

	results := make(chan string, 3)
	var wg sync.WaitGroup

	wg.Add(3)
	go computeSquare(6, results, &wg)
	go computeCube(4, results, &wg)
	go computeFibonacci(8, results, &wg)

	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println("\nCollected Concurrent Results:")
	for msg := range results {
		fmt.Println(" ->", msg)
	}

	fmt.Println("\nAll goroutines completed successfully.")
}

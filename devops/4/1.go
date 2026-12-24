package main

import (
	"fmt"
	"sync"
)

// Вычисление i-го числа Фибоначчи
func fibonacci1(i int) int {
	if i <= 1 {
		return i
	}

	a, b := 0, 1

	for j := 2; j <= i; j++ {
		a, b = b, a+b
	}

	return b
}

// Вычисление факториала
func factorial1(i int) int {
	result := 1

	for j := 2; j <= i; j++ {
		result *= j
	}

	return result
}

func first() {
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(2)

		go func(n int) {
			defer wg.Done()
			fmt.Println("Фибоначчи", n, "=", fibonacci1(n))
		}(i)

		go func(n int) {
			defer wg.Done()
			fmt.Println("Факториал", n, "=", factorial1(n))
		}(i)
	}

	wg.Wait()
}

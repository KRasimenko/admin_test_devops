package main

import (
	"fmt"
	"sync"
)

func fibonacci2(n int) int {
	if n <= 1 {
		return n
	}

	a, b := 0, 1

	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}

	return b
}

func factorial2(n int) int {
	result := 1

	for i := 2; i <= n; i++ {
		result *= i
	}

	return result
}

func main() {
	numbers := make([]int, 10)

	fmt.Println("Введите 10 чисел от 0 до 20:")

	for i := 0; i < 10; i++ {
		fmt.Scan(&numbers[i])
	}

	var wg sync.WaitGroup

	for _, n := range numbers {
		wg.Add(2)

		go func(num int) {
			defer wg.Done()
			fmt.Println("Фибоначчи", num, "=", fibonacci2(num))
		}(n)

		go func(num int) {
			defer wg.Done()
			fmt.Println("Факториал", num, "=", factorial2(num))
		}(n)
	}

	wg.Wait()
}

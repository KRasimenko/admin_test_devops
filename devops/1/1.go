package main

import "fmt"

func first() {
	var n int
	fmt.Print("Введите размер массива: ")
	fmt.Scan(&n)

	arr := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	for i := 0; i < n; i++ {
		if i%2 != 0 {
			arr[i] = 0
		}
	}

	fmt.Println("Результат:", arr)
}

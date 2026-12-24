package main

import "fmt"

func second() {
	var m, n int
	fmt.Print("Введите количество строк и столбцов: ")
	fmt.Scan(&m, &n)

	arr := make([][]int, m)

	for i := 0; i < m; i++ {
		arr[i] = make([]int, n)

		for j := 0; j < n; j++ {
			fmt.Scan(&arr[i][j])
		}
	}

	for j := 0; j < n; j++ {
		sum := 0

		for i := 0; i < m; i++ {
			sum += arr[i][j]
		}

		fmt.Printf("Сумма столбца %d: %d\n", j+1, sum)
	}
}

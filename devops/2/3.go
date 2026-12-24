package main

import "fmt"

func remove(arr []int, k int) []int {
	if k < 0 || k >= len(arr) {
		return arr
	}

	arr = append(arr[:k], arr[k+1:]...)

	return arr
}

func third() {
	arr := []int{10, 20, 30, 40, 50}

	arr = remove(arr, 2)

	fmt.Println("Результат:", arr)
}

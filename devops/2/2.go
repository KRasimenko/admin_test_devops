package main

import "fmt"

func insert(arr []int, k, value int) []int {
	if k < 0 || k > len(arr) {
		return arr
	}

	arr = append(arr, 0)
	copy(arr[k+1:], arr[k:len(arr)-1])
	arr[k] = value

	return arr
}

func second() {
	arr := []int{10, 20, 30, 40}

	arr = insert(arr, 2, 99)

	fmt.Println("Результат:", arr)
}

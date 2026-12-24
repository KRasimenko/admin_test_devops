package main

import "fmt"

func sum(arr []int, n int) int {
    if n == 0 {
        return 0
    }

    return arr[n-1] + sum(arr, n-1)
}

func first() {
    arr := []int{1, 2, 3, 4, 5}

    fmt.Println("Сумма элементов:", sum(arr, len(arr)))
}
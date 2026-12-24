package main

import "fmt"

func main() {
	var n int
	fmt.Print("Введите размер массива: ")
	fmt.Scan(&n)

	arr := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	maxIndex := -1

	for i := 0; i < n; i++ {
		if arr[i]%2 != 0 {
			if maxIndex == -1 || arr[i] > arr[maxIndex] {
				maxIndex = i
			}
		}
	}

	if maxIndex == -1 {
		fmt.Println("В массиве нет нечётных элементов")
		return
	}

	fmt.Println("Наибольший нечётный элемент:", arr[maxIndex])

	// Три циклических сдвига влево элементов справа от максимума
	for k := 0; k < 3; k++ {
		if maxIndex+1 < n {
			first := arr[maxIndex+1]

			for i := maxIndex + 1; i < n-1; i++ {
				arr[i] = arr[i+1]
			}

			arr[n-1] = first
		}
	}

	// Один циклический сдвиг вправо элементов слева от максимума
	if maxIndex > 0 {
		last := arr[maxIndex-1]

		for i := maxIndex - 1; i > 0; i-- {
			arr[i] = arr[i-1]
		}

		arr[0] = last
	}

	fmt.Println("Результат:", arr)
}

package main

import "fmt"

type Stack struct {
	items []int
}

// Добавление элемента в стек
func (s *Stack) Push(value int) {
	s.items = append(s.items, value)
}

// Извлечение элемента из стека
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}

	lastIndex := len(s.items) - 1
	value := s.items[lastIndex]
	s.items = s.items[:lastIndex]

	return value, true
}

// Просмотр верхнего элемента
func (s *Stack) Peek() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}

	return s.items[len(s.items)-1], true
}

func main() {
	s := Stack{}

	s.Push(10)
	s.Push(20)
	s.Push(30)

	value, ok := s.Peek()
	if ok {
		fmt.Println("Верхний элемент:", value)
	}

	value, ok = s.Pop()
	if ok {
		fmt.Println("Извлечённый элемент:", value)
	}

	value, ok = s.Peek()
	if ok {
		fmt.Println("Верхний элемент:", value)
	}
}

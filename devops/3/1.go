package main

import "fmt"

type Queue struct {
	items []int
}

// Добавление элемента в очередь
func (q *Queue) Enqueue(value int) {
	q.items = append(q.items, value)
}

// Извлечение элемента из очереди
func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}

	value := q.items[0]
	q.items = q.items[1:]

	return value, true
}

// Просмотр следующего элемента
func (q *Queue) Peek() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}

	return q.items[0], true
}

func first() {
	q := Queue{}

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	next, hasNext := q.Peek()
	if hasNext {
		fmt.Println("Следующий элемент:", next)
	}

	value, ok := q.Dequeue()
	if ok {
		fmt.Println("Извлечённый элемент:", value)
	}

	next, hasNext = q.Peek()
	if hasNext {
		fmt.Println("Следующий элемент:", next)
	}
}

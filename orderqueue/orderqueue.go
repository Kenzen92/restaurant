package orderqueue

import (
	"fmt"
	"restaurant/entities"
	"sync"
)

type OrderQueue struct {
	items []*entities.Dish
	lock  sync.Mutex
}

// Helper function to create a new order queue
func NewOrderQueue() *OrderQueue {
	return &OrderQueue{
		items: make([]*entities.Dish, 0),
	}
}

// Enqueue adds an element to the rear of the queue
func (q *OrderQueue) Enqueue(value *entities.Dish) {
	q.lock.Lock()
	defer q.lock.Unlock()
	q.items = append(q.items, value)
}

// Dequeue removes and returns an element from the front of the queue
func (q *OrderQueue) Dequeue() (*entities.Dish, error) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.IsEmpty() {
		return nil, fmt.Errorf("empty queue")
	}
	value := q.items[0]
	q.items[0] = nil // Zero out the element (optional)
	q.items = q.items[1:]
	return value, nil
}

// CheckFront returns the front element without removing it
func (q *OrderQueue) CheckFront() ([]*entities.Dish, error) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.IsEmpty() {
		return nil, fmt.Errorf("empty queue")
	}
	return []*entities.Dish{q.items[0]}, nil
}

// IsEmpty checks if the queue is empty
func (q *OrderQueue) IsEmpty() bool {
	q.lock.Lock()
	defer q.lock.Unlock()
	return len(q.items) == 0
}

// Size returns the number of elements in the queue
func (q *OrderQueue) Size() int {
	q.lock.Lock()
	defer q.lock.Unlock()
	return len(q.items)
}

// PrintOrderQueue displays all elements in the queue
func (q *OrderQueue) PrintOrderQueue() {
	q.lock.Lock()
	defer q.lock.Unlock()

	if len(q.items) == 0 {
		fmt.Println("OrderQueue is empty")
		return
	}
	for _, item := range q.items {
		fmt.Printf("%v ", item)
	}
	fmt.Println()
}

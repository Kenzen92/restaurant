package waiter

import (
	"fmt"
	"restaurant/customer"
	"restaurant/entities"
	"restaurant/orderqueue"
	"sync"
	"time"
)

// This package will contain waiter-related functionality
// For now the Waiter struct is in the entities package
type Waiter struct {
	Name string
}

func CreateWaiter(name string) *Waiter {
	return &Waiter{Name: name}
}

func (w *Waiter) TakeOrder(c *customer.Customer, orderQueue *orderqueue.OrderQueue, lock *sync.Mutex) {
	// Simulate taking an order and adding it to the order queue
	lock.Lock()
	defer lock.Unlock()
	if len(c.Order) == 0 {
		return // No order to take
	}
	order := c.Order[0] // Take the first order for simplicity
	c.Order = c.Order[1:]
	fmt.Printf("%s is taking order of %s from %s\n", w.Name, order.Name, c.Name)
	// Add the order to the order queue
	orderQueue.Enqueue(order)
}

func (w *Waiter) ServeDish(c *customer.Customer, dish *entities.Dish) {
	// Simulate serving the dish to the customer
	if c == nil || dish == nil {
		return
	}
	// Serve the dish
	fmt.Printf("%s is serving %s to %s\n", w.Name, dish.Name, c.Name)
}

func (w *Waiter) Start(customers []*customer.Customer, orderQueue *orderqueue.OrderQueue, gantryQueue *orderqueue.OrderQueue, customerLock *sync.Mutex) {
	for {
		// Take orders from customers
		for _, c := range customers {
			w.TakeOrder(c, orderQueue, customerLock)
			time.Sleep(500 * time.Millisecond) // Short delay between taking orders
		}

		// Try to dequeue a dish directly (avoid IsEmpty+Dequeue TOCTOU)
		dish, err := gantryQueue.Dequeue()
		if err == nil {
			// Find a customer with a matching order
			for _, c := range customers {
				// TODO: In a real system, we would match the dish to the specific customer who ordered it
				// For now, just serve to any customer
				w.ServeDish(c, dish)
				break
			}
		}

		time.Sleep(1 * time.Second) // Wait a bit before the next round
	}
}

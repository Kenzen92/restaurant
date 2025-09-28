package customer

import (
	"fmt"
	"math/rand"
	"restaurant/entities"
	"sync"

	"github.com/0x6flab/namegenerator"
)

// Customer represents a restaurant customer
type Customer struct {
	Name  string
	Order []*entities.Dish
	ID    int
}

// Seat represents a seat at a table with an assigned customer
type Seat struct {
	Customer *Customer
}

// Table represents a dining table with seats
type Table struct {
	Number int
	Seats  [4]*Seat
}

// PayBill handles the customer paying their bill
func (c *Customer) PayBill(amount float64) {
	fmt.Printf("Customer %s has paid the bill of $%.2f\n", c.Name, amount)
}

// PlaceOrder handles the order placement logic for a customer
func (c *Customer) PlaceOrder(lock *sync.Mutex, dishes ...*entities.Dish) {
	lock.Lock()
	defer lock.Unlock()
	c.Order = append(c.Order, dishes...)
}

func (c *Customer) Start(menu [5]entities.Dish, lock *sync.Mutex) {
	// Random number between 0 and DishCount-1
	dish := menu[rand.Intn(5)]
	c.PlaceOrder(lock, &dish)
}

func CreateCustomer(cid int, menu [5]entities.Dish, orderLock *sync.Mutex) Customer {
	generator := namegenerator.NewGenerator()
	name := generator.Generate()
	dishArray := []*entities.Dish{}
	c := Customer{name, dishArray, cid}
	go c.Start(menu, orderLock) // Start the customer's ordering process on a thread
	return c
}

func CreateTable(tid int) Table {
	var seats [4]*Seat
	return Table{
		Number: tid,
		Seats:  seats,
	}
}

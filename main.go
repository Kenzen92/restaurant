package main

import (
	"fmt"
	"restaurant/chef"
	"restaurant/customer"
	"restaurant/entities"
	"restaurant/orderqueue"
	"restaurant/waiter"
	"sync"
	"time"
)

const CustomerCount = 10
const WaiterCount = 2
const ChefCount = 3
const DishCount = 5

var ingredient1 = entities.Ingredient{Name: "fish", Quantity: 10}
var ingredient2 = entities.Ingredient{Name: "chips", Quantity: 100}
var ingredient3 = entities.Ingredient{Name: "salad", Quantity: 50}
var ingredient4 = entities.Ingredient{Name: "steak", Quantity: 20}
var ingredient5 = entities.Ingredient{Name: "potato", Quantity: 80}

var (
	menu         [DishCount]entities.Dish
	customers    []*customer.Customer
	waiters      []*waiter.Waiter
	chefs        []*chef.Chef
	customerLock *sync.Mutex
)

func init() {
	fmt.Println("Initializing restaurant simulation...")

	// Create the menu by making dishes
	menu = [DishCount]entities.Dish{
		{
			Price:         10.00,
			Name:          "fish & chips",
			TimeToPrepare: 2,
			Ingredients:   []entities.Ingredient{ingredient1, ingredient2},
		},
		{
			Price:         12.00,
			Name:          "steak & salad",
			TimeToPrepare: 3,
			Ingredients:   []entities.Ingredient{ingredient3, ingredient4},
		},
		{
			Price:         8.00,
			Name:          "vegetable stir fry",
			TimeToPrepare: 2,
			Ingredients:   []entities.Ingredient{ingredient5},
		},
		{
			Price:         15.00,
			Name:          "grilled salmon",
			TimeToPrepare: 4,
			Ingredients:   []entities.Ingredient{ingredient1},
		},
		{
			Price:         7.00,
			Name:          "chicken salad",
			TimeToPrepare: 3,
			Ingredients:   []entities.Ingredient{ingredient3},
		},
	}
	// Make the customers
	customers = []*customer.Customer{}
	customerLock = &sync.Mutex{} // Create a mutex for customer orders
	for i := 0; i < CustomerCount; i++ {
		c := customer.CreateCustomer(i, menu, customerLock)
		customers = append(customers, &c)
	}
	// Seat the customers at a table
	for i, c := range customers {
		table := customer.CreateTable(i / 4)
		seat := &customer.Seat{Customer: c}
		table.Seats[i%4] = seat
		fmt.Printf("Seated customer %s at table %d, seat %d\n", c.Name, table.Number, i%4)
	}

	// Make the waiters
	waiters = []*waiter.Waiter{}
	for i := 0; i < WaiterCount; i++ {
		w := waiter.CreateWaiter(fmt.Sprintf("Waiter%d", i+1))
		waiters = append(waiters, w)
	}

	// Make the chefs
	chefs = []*chef.Chef{}
	for i := 0; i < ChefCount; i++ {
		c := chef.CreateChef(fmt.Sprintf("Chef%d", i+1))
		chefs = append(chefs, c)
	}
}
func main() {
	fmt.Println("Restaurant is open for business!")

	// Create a queue of orders for the kitchen to process
	orderQueue := orderqueue.OrderQueue{}

	// Create a gantry queue where chefs place completed dishes for waiters to pick up
	gantryQueue := orderqueue.OrderQueue{}

	lock := sync.Mutex{}

	// Start the customer routines first so they can place orders
	for _, c := range customers {
		go c.Start(menu, &lock)
	}

	// Give customers a moment to place their initial orders
	time.Sleep(2 * time.Second)

	// Start the chef routines
	for _, c := range chefs {
		go c.Start(&orderQueue, &gantryQueue)
	}

	for _, w := range waiters {
		go w.Start(customers, &orderQueue, &gantryQueue, customerLock)
	}

	// Keep the program running
	fmt.Println("Press Ctrl+C to exit...")
	select {}
}

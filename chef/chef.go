package chef

import (
	"fmt"
	"restaurant/entities"
	"restaurant/orderqueue"
	"time"
)

type Chef struct {
	Name string
}

func CreateChef(name string) *Chef {
	return &Chef{Name: name}
}

func PrepareDish(c *Chef, d *entities.Dish, oQ *orderqueue.OrderQueue) {
	// Simulate dish preparation
	item, err := oQ.Dequeue()
	if err != nil {
		fmt.Println("Error dequeuing order:", err)
		return
	}
	fmt.Printf("%s is preparing %s\n", c.Name, item.Name)
	for _, ingredient := range d.Ingredients {
		fmt.Printf("Using ingredient: %s, Quantity: %d\n", ingredient.Name, ingredient.Quantity)
		ingredient.Quantity -= 1 // Simulate using one unit of the ingredient
		fmt.Printf("Remaining %s: %d\n", ingredient.Name, ingredient.Quantity)
	}
	// Simulate time taken to prepare the dish
	time.Sleep(time.Duration(item.TimeToPrepare) * time.Second)
}

func (c *Chef) Start(oq *orderqueue.OrderQueue, gq *orderqueue.OrderQueue) {
	for {
		if !oq.IsEmpty() {
			item, err := oq.Dequeue()
			if err != nil {
				fmt.Println("Error dequeuing order:", err)
				continue
			}
			fmt.Printf("%s is preparing %s\n", c.Name, item.Name)
			for _, ingredient := range item.Ingredients {
				fmt.Printf("Using ingredient: %s, Quantity: %d\n", ingredient.Name, ingredient.Quantity)
				ingredient.Quantity -= 1 // Simulate using one unit of the ingredient
				fmt.Printf("Remaining %s: %d\n", ingredient.Name, ingredient.Quantity)
			}
			// Simulate time taken to prepare the dish
			time.Sleep(time.Duration(item.TimeToPrepare) * time.Second)

			// Place the prepared dish on the gantry
			fmt.Printf("%s has finished preparing %s and placed it on the gantry\n", c.Name, item.Name)
			gq.Enqueue(item)
		}
		time.Sleep(500 * time.Millisecond) // Small delay to prevent busy-waiting
	}
}

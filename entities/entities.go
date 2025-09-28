package entities

// Ingredient represents a food ingredient with its quantity
type Ingredient struct {
	Name     string
	Quantity int
}

// Dish represents a menu item with its ingredients and preparation details
type Dish struct {
	Price         float64
	Name          string
	TimeToPrepare int // seconds
	Ingredients   []Ingredient
}

package main

import "fmt"

type Product struct {
	Name  string
	Price float64
}

func (p Product) GetPrice() float64 {
	return p.Price
}

type Priced interface {
	GetPrice() float64
}

func showPrice(item Priced) {
	fmt.Printf("Price: $%.2f\n", item.GetPrice())
}

func main() {
	product := Product{Name: "Pen", Price: 2.00}

	fmt.Println("Product:", product.Name)
	showPrice(product)
}

package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	num := rand.IntN(100)
	if num <= 0 {
		fmt.Println(num, "is zero or  negative")

	} else if num <= 10 {
		fmt.Println(num, "has 1 digit")
	} else {
		fmt.Println(num, "has multiple digits")
	}
}

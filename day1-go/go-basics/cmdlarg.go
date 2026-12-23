package main

import (
	"fmt"
	"os"
	"strconv" // string convertion converts values to string and vie versa
) //atoi converts a string to an integer strconv for converting values

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Enter a number")
		return
	}

	number, err := strconv.Atoi(os.Args[1])

	if err != nil {
		fmt.Println("Invalid number")
		return
	}

	fmt.Println(number + 10)
}

package main

import "fmt"

func main() {
	stack :=[]int{}

	stack = append(stack,10)
	stack = append(stack,20)
	stack = append(stack,30)

	fmt.Println(stack)

	stack = stack[:len(stack)-1]

	fmt.Println(stack)
}

package main

import "fmt"

type Node struct {
	value int
	next *Node
}

func main() {
	first := &Node{value: 10}
	second := &Node{value: 20}
	third := &Node{value: 30}

	first.next = second
	second.next = third

	current := first

	for current != nil {
		fmt.Println(current.value)
		current = current.next
	}

}

/*
===== LINKED LIST MENU =====

1. Insert a node
2. Delete a node
3. Display the list
4. Search an element
5. Exit

Enter your choice:
*/

package main

import (
	"fmt"
	"linkedlist-project/linkedlist"
)

func main() {
	var list linkedlist.List

	for {
		fmt.Println("\n===== LINKED LIST MENU =====")
		fmt.Println("1. Insert a node")
		fmt.Println("2. Delete a node")
		fmt.Println("3. Display the list")
		fmt.Println("4. Search an element")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var value int
			fmt.Print("Enter value: ")
			fmt.Scan(&value)
			list.Insert(value)

		case 2:
			var value int
			fmt.Print("Enter value to delete: ")
			fmt.Scan(&value)

			if list.Delete(value) {
				fmt.Println("Node deleted!")
			} else {
				fmt.Println("Value not found!")
			}

		case 3:
			list.Display()

		case 4:
			var value int
			fmt.Print("Enter value to search: ")
			fmt.Scan(&value)

			if list.Search(value) {
				fmt.Println("Value found!")
			} else {
				fmt.Println("Value not found!")
			}

		case 5:
			fmt.Println("Exiting program...")
			return

		default:
			fmt.Println("Invalid choice!")
		}
	}
}

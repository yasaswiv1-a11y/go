package linkedlist

import "fmt"

type Node struct {
	Data int
	Next *Node
}
type List struct {
	Head *Node
}

func (l *List) Insert(value int) {
	newNode := &Node{Data: value}

	if l.Head == nil {
		l.Head = newNode
		return
	}

	current := l.Head

	for current.Next != nil {
		current = current.Next
	}

	current.Next = newNode
}
func (l *List) Display() {
	current := l.Head

	if current == nil {
		fmt.Println("List is empty")
		return
	}

	for current != nil {
		fmt.Print(current.Data, " -> ")
		current = current.Next
	}

	fmt.Println("nil")
}

func (l *List) Search(value int) bool {
	current := l.Head

	for current != nil {
		if current.Data == value {
			return true
		}
		current = current.Next
	}

	return false
}
func (l *List) Delete(value int) bool {
	if l.Head == nil {
		return false
	}

	if l.Head.Data == value {
		l.Head = l.Head.Next
		return true
	}

	current := l.Head

	for current.Next != nil {
		if current.Next.Data == value {
			current.Next = current.Next.Next
			return true
		}
		current = current.Next
	}

	return false
}

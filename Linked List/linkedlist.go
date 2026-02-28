package main

import (
	"errors"
	"fmt"
)

// Node

type Node[T comparable] struct {
	data T
	next *Node[T]
}

// LinkedList

type LinkedList[T comparable] struct {
	head *Node[T]
	tail *Node[T]
	size int
}

// NewLinkedList creates and return a new empty linked list
func NewLinkedList[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{
		head: nil,
		tail: nil,
		size: 0,
	}

}

// ======= Insert Methods =======
// InsertAtBeginning adds a new node at the start of the list
func (ll *LinkedList[T]) InsertAtBeginning(data T) {
	newNode := &Node[T]{data: data, next: ll.head}
	ll.head = newNode

	if ll.size == 0 {
		ll.tail = newNode
	}
	ll.size++
	fmt.Printf("Inserted %v at the beginning\n", data)
}

// InsertAtEnd adds a new node at the end of the list
func (ll *LinkedList[T]) InsertAtEnd(data T) {
	newNode := &Node[T]{data: data, next: nil}
	if ll.size == 0 {
		ll.head = newNode
		ll.tail = newNode
	} else {
		ll.tail.next = newNode
		ll.tail = newNode
	}
	ll.size++
	fmt.Printf("Inserted %v at the end\n", data)
}

// InsertAtPosition inserts a node at a specific position
func (ll *LinkedList[T]) InsertAtPosition(data T, position int) error {
	if position < 0 || position > ll.size {
		return errors.New("position out of bounds")
	}

	if position == 0 {
		ll.InsertAtBeginning(data)
		return nil
	}

	if position == ll.size {
		ll.InsertAtEnd(data)
		return nil
	}

	newNode := &Node[T]{data: data, next: nil}
	current := ll.head

	for i := 0; i < position-1; i++ {
		current = current.next
	}
	newNode.next = current.next
	current.next = newNode
	ll.size++
	fmt.Printf("Inserted %v at position %d\n", data, position)
	return nil
}

// InsertAfter inserts a new node after a node with the given value
func (ll *LinkedList[T]) InsertAfter(data T, afterValue T) error {
	current := ll.head

	for current != nil {
		if current.data == afterValue {
			newNode := &Node[T]{data: data, next: current.next}
			current.next = newNode
			if newNode.next == nil {
				ll.tail = newNode
			}
			ll.size++
			fmt.Printf("Inserted %v after %v\n", data, afterValue)
			return nil
		}
		current = current.next
	}
	return errors.New("value not found")
}

// ===== Delete Methods =======
// DeleteAtBeginning removes the first node of the list
func (ll *LinkedList[T]) DeleteAtBeginning() (T, error) {
	var zero T

	if ll.head == nil {
		return zero, errors.New("linked list is empty")
	}

	data := ll.head.data
	ll.head = ll.head.next
	ll.size--

	if ll.size == 0 {
		ll.tail = nil
	}
	fmt.Printf("Deleted %v from the beginning\n", data)
	return data, nil
}

// DeleteAtEnd removes the last node of the list
func (ll *LinkedList[T]) DeleteAtEnd() (T, error) {
	var zero T
	if ll.head == nil {
		return zero, errors.New("linked list is empty")
	}

	if ll.head.next == nil {
		data := ll.head.data
		ll.head = nil
		ll.tail = nil
		ll.size--
		fmt.Printf("Deleted %v from the end\n", data)
		return data, nil
	}

	current := ll.head
	for current.next != ll.tail {
		current = current.next
	}

	data := current.next.data
	current.next = nil
	ll.tail = current
	ll.size--
	fmt.Printf("Deleted %v from the end\n", data)
	return data, nil
}

// DeleteByValue remove the first occurance of a mode with the given value
func (ll *LinkedList[T]) DeleteByValue(value T) (T, error) {
	var zero T
	if ll.head == nil {
		return zero, errors.New("linked list is empty")
	}
	current :=  ll.head
	if current.data == value {
		return ll.DeleteAtBeginning()
	}

	for current.next != nil {
		if current.next.data == value {
			data := current.next.data
			current.next = current.next.next
			if current.next == nil {
				ll.tail = current
			}
			ll.size--
			fmt.Printf("Deleted %v from the list\n", data)
			return data, nil
		}
		current = current.next
	}
	return zero, errors.New("value not found")
}

// ===== Display =======
// Display prints the elements of the linked list
func (ll *LinkedList[T]) Display() {
	if ll.head == nil {
		fmt.Println("Linked list is empty")
		return
	}

	current := ll.head
	fmt.Print("Head ->")
	for current != nil {
		fmt.Printf("%v", current.data)
		if current.next != nil {
			fmt.Print("->")
		}
		current = current.next
	}
	fmt.Println("-> nil")
}

//Reverse reverse the linked list
func (ll *LinkedList[T]) Reverse() {
	var prev *Node[T] = nil
	current := ll.head
	ll.tail = ll.head
	for current != nil {
		next := current.next
		current.next = prev
		prev = current
		current = next
	}
	ll.head = prev
}
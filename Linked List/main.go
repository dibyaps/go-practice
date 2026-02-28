package main

func main() {
	ll := NewLinkedList[int]()
	ll.InsertAtBeginning(5)
	ll.InsertAtBeginning(10)
	ll.InsertAtEnd(20)
	ll.InsertAtEnd(25)
	ll.Display()
	ll.InsertAtPosition(15, 2)
	ll.Display()
}
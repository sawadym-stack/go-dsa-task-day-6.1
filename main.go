package main

import "fmt"

func insertArray(arr []int, index int, value int) []int {
	if index < 0 || index > len(arr) {
		return arr
	}
	arr = append(arr, 0)
	copy(arr[index+1:], arr[index:])
	arr[index] = value
	return arr
}

func deleteArray(arr []int, index int) []int {
	if index < 0 || index >= len(arr) {
		return arr
	}
	return append(arr[:index], arr[index+1:]...)
}

func searchArray(arr []int, key int) int {
	for i, v := range arr {
		if v == key {
			return i
		}
	}
	return -1
}

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) Insert(val int) {
	newNode := &Node{data: val}
	if ll.head == nil {
		ll.head = newNode
		return
	}
	temp := ll.head
	for temp.next != nil {
		temp = temp.next
	}
	temp.next = newNode
}

func (ll *LinkedList) Delete(val int) {
	if ll.head == nil {
		return
	}
	if ll.head.data == val {
		ll.head = ll.head.next
		return
	}
	prev := ll.head
	curr := ll.head.next
	for curr != nil && curr.data != val {
		prev = curr
		curr = curr.next
	}
	if curr != nil {
		prev.next = curr.next
	}
}

func arrayToLinkedList(arr []int) *LinkedList {
	ll := &LinkedList{}
	for _, v := range arr {
		ll.Insert(v)
	}
	return ll
}

func (ll *LinkedList) Display() {
	temp := ll.head
	for temp != nil {
		fmt.Print(temp.data, " ")
		temp = temp.next
	}
	fmt.Println()
}

type Stack struct {
	items []int
}

func (s *Stack) Push(val int) {
	s.items = append(s.items, val)
}

func (s *Stack) Pop() int {
	if len(s.items) == 0 {
		return -1
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top
}

func (s *Stack) Peek() int {
	if len(s.items) == 0 {
		return -1
	}
	return s.items[len(s.items)-1]
}

type Queue struct {
	items []int
}

func (q *Queue) Enqueue(val int) {
	q.items = append(q.items, val)
}

func (q *Queue) Dequeue() int {
	if len(q.items) == 0 {
		return -1
	}
	front := q.items[0]
	q.items = q.items[1:]
	return front
}

func main() {
	arr := []int{10, 20, 30}
	arr = insertArray(arr, 1, 15)
	arr = deleteArray(arr, 2)
	fmt.Println(arr)
	fmt.Println(searchArray(arr, 20))

	ll := arrayToLinkedList([]int{1, 2, 3, 4})
	ll.Insert(5)
	ll.Delete(3)
	ll.Display()

	stack := Stack{}
	stack.Push(10)
	stack.Push(20)
	stack.Push(30)
	fmt.Println(stack.Pop())
	fmt.Println(stack.Peek())

	queue := Queue{}
	queue.Enqueue(100)
	queue.Enqueue(200)
	queue.Enqueue(300)
	fmt.Println(queue.Dequeue())
	fmt.Println(queue.Dequeue())
}

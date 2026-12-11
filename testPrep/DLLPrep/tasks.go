package main

import "fmt"

func merge(left, right *List[int]) *List[int] {
	result := NewList[int]()

	for !left.IsEmpty() && !right.IsEmpty() {
		if left.head.element < right.head.element {
			result.InsertNodeAsLast(left.DetachHead())
		} else {
			result.InsertNodeAsLast(right.DetachHead())
		}
	}

	if left.IsEmpty() {
		result.Join(right)
	}

	if right.IsEmpty() {
		result.Join(left)
	}

	return result
}

func Split[T any](list *List[T], index int) (*List[T], *List[T]) {
	if index < 0 || index > list.size {
		panic("Index overflow!")
	}
	list1, list2 := NewList[T](), NewList[T]()

	for i := 0; i < index; i++ {
		list1.InsertNodeAsLast(list.DetachHead())
	}
	for !list.IsEmpty() {
		list2.InsertNodeAsLast(list.DetachHead())
	}

	return list1, list2
}

func RemoveDuplicates[T comparable](list *List[T]) {
	result := NewList[T]()
	for !list.IsEmpty() {
		nodeToAdd := list.DetachHead()
		if result.IsEmpty() {
			result.InsertNodeAsLast(nodeToAdd)
		} else {
			var flag bool = false
			currNode := result.First()
			for iter := 0; iter < result.size; iter++ {
				if nodeToAdd.Element() == currNode.Element() {
					flag = true
				}
				currNode = currNode.prev
			}
			if !flag {
				result.InsertNodeAsLast(nodeToAdd)
			}
			flag = false
		}
	}
	*list = *result
}

func Reverse[T any](list *List[T]) {
	result := NewList[T]()
	for !list.IsEmpty() {
		result.InsertNodeAsLast(list.DetachTail())
	}
	*list = *result
}

func Rotate[T any](list *List[T], k int) {
	if list.size <= 1 {
		return
	}

	k %= list.size

	if k < 0 {
		k += list.size
	}

	for i := 0; i < k; i++ {
		list.InsertNodeAsFirst(list.DetachTail())
	}
}

func RemoveAll[T comparable](list *List[T], value T) {
	currNode := list.head

	for !(currNode == nil) {
		next := currNode.prev

		if currNode.Element() == value {
			list.DetachNode(currNode)
		}

		currNode = next
	}

}

func IsPalindrome[T comparable](list *List[T]) bool {
	if list.size <= 1 {
		return true
	}

	head := list.First()
	tail := list.Last()

	for i := 0; i < (list.size / 2); i++ {
		if !(head.Element() == tail.Element()) {
			return false
		}
		head = head.prev
		tail = tail.next
	}

	return true
}

type BrowserHistory struct {
	list    List[string]
	current *Node[string]
}

func NewBrowserHistory() *BrowserHistory {
	return &BrowserHistory{
		list:    *NewList[string](),
		current: nil,
	}
}

func (history *BrowserHistory) Visit(value string) {
	if history.list.IsEmpty() {
		history.list.AddBack(value)
		history.current = history.list.tail
		return
	}

	for history.current.prev != nil {
		history.list.DetachNode(history.current.prev)
	}

	history.list.AddAfter(history.current, value)
	history.current = history.current.prev

}

func (history *BrowserHistory) Current() string {
	return history.current.Element()
}

func (history *BrowserHistory) Forward() {
	if history.current != nil && history.current.prev != nil {
		history.current = history.current.prev
	}
}

func (history *BrowserHistory) Back() {
	if history.current != nil && history.current.next != nil {
		history.current = history.current.next
	}
}

func (history *BrowserHistory) PrintHistory() {
	fmt.Print(history.list.Data())
}

func main() {
	//browser history
	history := NewBrowserHistory()

	history.Visit("google.com")
	history.Visit("github.com")
	history.Visit("youtube.com")

	fmt.Println("Current:", history.Current())

	history.Back()
	fmt.Println("After Back:", history.Current())

	history.Back()
	fmt.Println("After Back:", history.Current())

	history.Forward()
	fmt.Println("After Forward:", history.Current())

	history.Visit("stackoverflow.com")

	fmt.Println("After new Visit:", history.Current())
	history.PrintHistory()

	//merge
	list1 := NewList[int]()
	list2 := NewList[int]()

	for _, v := range []int{1, 4, 7, 10} {
		list1.AddBack(v)
	}

	for _, v := range []int{2, 3, 8, 9} {
		list2.AddBack(v)
	}

	fmt.Println("List 1:", list1.Data())
	fmt.Println("List 2:", list2.Data())

	merged := merge(list1, list2)

	fmt.Println("Merged:", merged.Data())
	fmt.Println("List 1 after merge:", list1.Data())
	fmt.Println("List 2 after merge:", list2.Data())

	//split
	list := NewList[int]()

	for _, v := range []int{10, 20, 30, 40, 50} {
		list.AddBack(v)
	}

	fmt.Println("Original:", list.Data())

	first, second := Split(list, 2)

	fmt.Println("First list:", first.Data())
	fmt.Println("Second list:", second.Data())

	fmt.Println("Original after split:", list.Data())

	//remove duplicates
	list = NewList[int]()

	values := []int{4, 2, 4, 7, 2, 9, 7}
	for _, v := range values {
		list.AddBack(v)
	}

	fmt.Println("Before:", list.Data())

	RemoveDuplicates(list)

	fmt.Println("After: ", list.Data())

	//reverse
	list = NewList[int]()

	values = []int{10, 20, 30, 40, 50}
	for _, v := range values {
		list.AddBack(v)
	}

	fmt.Println("Before:", list.Data())

	Reverse(list)

	fmt.Println("After: ", list.Data())

	//rotate
	list = NewList[int]()

	values = []int{1, 2, 3, 4, 5}
	for _, v := range values {
		list.AddBack(v)
	}

	fmt.Println("Before:", list.Data())

	k := 2
	Rotate(list, k)

	fmt.Println("After: ", list.Data())

	//remove All
	list = NewList[int]()

	values = []int{3, 5, 3, 7, 3, 9, 5}

	for _, v := range values {
		list.AddBack(v)
	}

	fmt.Println("Before:", list.Data())

	RemoveAll(list, 3)

	fmt.Println("After: ", list.Data())

	//IsPalindrome
	list = NewList[int]()

	values = []int{1, 2, 3, 2, 1}

	for _, v := range values {
		list.AddBack(v)
	}

	fmt.Println("List:", list.Data())
	fmt.Println("Is palindrome:", IsPalindrome(list))

	// Test another list
	list2 = NewList[int]()

	for _, v := range []int{1, 2, 3, 4} {
		list2.AddBack(v)
	}

	fmt.Println("List:", list2.Data())
	fmt.Println("Is palindrome:", IsPalindrome(list2))
}

//list

type Node[Element any] struct {
	element Element
	next    *Node[Element]
	prev    *Node[Element]
}

func NewNode[Element any](element Element) *Node[Element] {
	return &Node[Element]{
		element: element,
		next:    nil,
		prev:    nil,
	}
}

func (node *Node[Element]) Element() Element {
	return node.element
}

func (node *Node[Element]) SetElement(element Element) {
	node.element = element
}

func (node *Node[Element]) Next() *Node[Element] {
	return node.next
}

func (node *Node[Element]) Prev() *Node[Element] {
	return node.prev
}

type List[Element any] struct {
	head *Node[Element]
	tail *Node[Element]
	size int
}

func NewList[Element any]() *List[Element] {
	return &List[Element]{}
}

func (list *List[Element]) IsEmpty() bool {
	return list.size == 0
}

func (list *List[Element]) Size() int {
	return list.size
}

func (list *List[Element]) First() *Node[Element] {
	return list.head
}

func (list *List[Element]) Last() *Node[Element] {
	return list.tail
}

func (list *List[Element]) AddFront(element Element) {
	node := NewNode(element)
	if list.head == nil {
		list.tail = node
	} else {
		list.head.next = node
		node.prev = list.head
	}
	list.head = node
	list.size++
}

func (list *List[Element]) AddBack(element Element) {
	node := NewNode(element)
	if list.tail == nil {
		list.head = node
	} else {
		list.tail.prev = node
		node.next = list.tail
	}
	list.tail = node
	list.size++
}

func (list *List[Element]) AddBefore(before *Node[Element], element Element) {
	if before == list.head {
		list.AddFront(element)
		return
	}
	node := NewNode(element)
	node.next = before.next
	node.prev = before
	before.next.prev = node
	before.next = node
	list.size++
}

func (list *List[Element]) AddAfter(after *Node[Element], element Element) {
	if after == list.tail {
		list.AddBack(element)
		return
	}

	node := NewNode(element)

	node.prev = after
	node.next = after.prev

	after.prev.next = node
	after.prev = node

	list.size++
}

func (list *List[Element]) RemoveFront() (Element, bool) {
	if list.size == 0 {
		var zero Element
		return zero, false
	}
	element := list.First().Element()
	list.head = list.head.prev
	list.head.next = nil
	list.size--
	return element, true
}

func (list *List[Element]) RemoveBack() (Element, bool) {
	if list.size == 0 {
		var zero Element
		return zero, false
	}
	element := list.Last().Element()
	list.tail = list.tail.next
	list.tail.prev = nil
	list.size--
	return element, true
}

func (list *List[Element]) RemoveNode(node *Node[Element]) Element {
	next := node.next
	prev := node.prev
	next.prev = prev
	prev.next = next
	list.size--
	return node.Element()
}

func ListFromNode[Element any](node *Node[Element]) *List[Element] {
	// just in case ensure that the node is fully detached
	node.next = nil
	node.prev = nil
	return &List[Element]{
		head: node,
		tail: node,
		size: 1,
	}
}

func (list *List[Element]) DetachHead() *Node[Element] {
	head := list.head
	if list.head.prev != nil {
		list.head.prev.next = nil
	}
	list.head = list.head.prev
	head.prev = nil
	list.size--
	if list.size == 0 {
		list.tail = nil
	}
	return head
}

func (list *List[Element]) DetachTail() *Node[Element] {
	tail := list.tail
	if list.tail.next != nil {
		list.tail.next.prev = nil
	}
	list.tail = list.tail.next
	tail.next = nil
	list.size--
	if list.size == 0 {
		list.head = nil
	}
	return tail
}

func (list *List[Element]) DetachNode(node *Node[Element]) {
	if list.head == node {
		list.DetachHead()
		return
	}
	if list.tail == node {
		list.DetachTail()
		return
	}
	node.next.prev = node.prev
	node.prev.next = node.next
	list.size--
	node.prev = nil
	node.next = nil
}

func (list *List[Element]) InsertNodeAsFirst(node *Node[Element]) {
	node.prev = list.head
	// just in case guard
	node.next = nil
	list.head.next = node
	list.head = node
	list.size++
}

func (list *List[Element]) InsertNodeAsLast(node *Node[Element]) {
	// Just in case guard
	node.next = nil
	node.prev = nil
	if list.IsEmpty() {
		list.head = node
		list.tail = node
	} else {
		list.tail.prev = node
		node.next = list.tail
		list.tail = node
	}
	list.size++
}

func (list *List[Element]) Join(other *List[Element]) {
	if other == nil || other.IsEmpty() {
		return
	}
	if list == nil {
		panic("Called Join on nil list")
	}
	if list.IsEmpty() {
		*list = *other
		return
	}

	list.tail.prev = other.head
	other.head.next = list.tail
	list.tail = other.tail
	list.size += other.size
}

// To reverse a LinkedList we just detach each node and assemble a new list
// by going from the head to the tail and building the new list from the tail.
func (list *List[Element]) Reverse() {
	if list.Size() <= 1 {
		return
	}
	/*
		newTail := list.head
		newHead := newTail
		iter := list.head.prev
		newTail.prev = nil
		for iter != nil {
			newHead.next = iter
			iter = iter.prev
			newHead.next.prev = newHead
			newHead = newHead.next
			newHead.next = nil
		}
		list.head = newHead
		list.tail = newTail
	*/
	reverse := ListFromNode(list.DetachHead())
	for !list.IsEmpty() {
		reverse.InsertNodeAsFirst(list.DetachHead())
	}
	*list = *reverse
}

func (list *List[Element]) Data() []Element {
	data := make([]Element, 0, list.size)
	for iter := list.head; iter != nil; iter = iter.prev {
		data = append(data, iter.Element())
	}
	return data
}

func (list *List[Element]) DataReverse() []Element {
	data := make([]Element, 0, list.size)
	for iter := list.tail; iter != nil; iter = iter.next {
		data = append(data, iter.Element())
	}
	return data
}

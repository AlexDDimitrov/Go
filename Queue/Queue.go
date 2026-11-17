package Queue

import "fmt"

type RingBuffer[T any] struct {
	data  []T
	first int
	last  int
	size  int
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity < 1 {
		panic(fmt.Sprintf("expecting capacity to be positive integer, got: %d", capacity))
	}
	return &RingBuffer[T]{
		data:  make([]T, capacity),
		first: 0,
		last:  0,
		size:  0,
	}
}

func (rb *RingBuffer[T]) IsEmpty() bool {
	return rb.size == 0
}

func (rb *RingBuffer[T]) IsFull() bool {
	return rb.size == len(rb.data)
}

func (rb *RingBuffer[T]) Enqueue(x T) {
	if rb.IsFull() {
		newCapacity := 2 * len(rb.data)
		tmp := make([]T, newCapacity)
		n := copy(tmp, rb.data[rb.first:])
		if rb.first != 0 {
			copy(tmp[n:], rb.data[:rb.first])
		}
		rb.last = len(rb.data)
		rb.data = tmp
		rb.first = 0
	}
	rb.data[rb.last] = x
	rb.last = (rb.last + 1) % len(rb.data)
	rb.size++
}

func (rb *RingBuffer[T]) Dequeue() (T, bool) {
	if rb.IsEmpty() {
		var zero T
		return zero, false
	}
	x := rb.data[rb.first]
	var zero T
	rb.data[rb.first] = zero
	rb.first = (rb.first + 1) % len(rb.data)
	rb.size--
	return x, true
}

func (rb *RingBuffer[T]) Pop() (T, bool) {
	if rb.IsEmpty() {
		var zero T
		return zero, false
	}
	prev := (rb.last - 1 + len(rb.data)) % len(rb.data)
	x := rb.data[prev]
	var zero T
	rb.data[prev] = zero
	rb.last = prev
	rb.size--
	return x, true
}

func (rb *RingBuffer[T]) First() (T, bool) {
	if rb.IsEmpty() {
		var zero T
		return zero, false
	}
	return rb.data[rb.first], true
}

func (rb *RingBuffer[T]) Last() (T, bool) {
	if rb.IsEmpty() {
		var zero T
		return zero, false
	}
	prev := (rb.last - 1 + len(rb.data)) % len(rb.data)
	return rb.data[prev], true
}

func (rb *RingBuffer[T]) Data() []T {
	res := make([]T, rb.size)
	for i := 0; i < rb.size; i++ {
		res[i] = rb.data[(rb.first+i)%len(rb.data)]
	}
	return res
}

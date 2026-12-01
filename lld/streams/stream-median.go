package main

import (
	"container/heap"
	"fmt"
)

type MinHeap []int

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(n any) {
	*h = append(*h, n.(int))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type MaxHeap struct {
	MinHeap
}

func (h MaxHeap) Less(i, j int) bool {
	return h.MinHeap[i] > h.MinHeap[j]
}

type MedianFinder struct {
	small *MaxHeap
	large *MinHeap
}

func NewMedianFinder() MedianFinder {
	small := &MaxHeap{}
	large := &MinHeap{}
	heap.Init(small)
	heap.Init(large)

	return MedianFinder{
		small: small,
		large: large,
	}
}

func (m *MedianFinder) AddNum(num int) {
	heap.Push(m.small, num)

	heap.Push(m.large, heap.Pop(m.small))

	if m.large.Len() > m.small.Len() {
		heap.Push(m.small, heap.Pop(m.large))
	}
}

func (m *MedianFinder) FindMedian() float64 {
	if m.small.Len() > m.large.Len() {
		return float64(m.small.MinHeap[0])
	}
	return float64(m.small.MinHeap[0]+(*m.large)[0]) / 2.0

}

func main() {
	m := NewMedianFinder()
	stream := []int{5, 4, 8, 2, 10}
	for _, num := range stream {
		m.AddNum(num)
		fmt.Printf("Added %d -> Current Median: %.1f\n", num, m.FindMedian())
	}
}

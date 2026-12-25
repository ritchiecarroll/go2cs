package main

import "fmt"

type Item struct {
	value string
	index int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func main() {
	pq := PriorityQueue{{"a", 0}, {"b", 1}}
	pq.Swap(0, 1)
	pq.Push(&Item{"c", 0})
	fmt.Println(pq[0].index, pq[2].index)
}

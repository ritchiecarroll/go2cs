package main

import "fmt"

type WatchSet map[<-chan struct{}]struct{}
type sendSet map[chan<- int]func(a, b int) (int, error)
type m2 map[[2]int]map[string]int
type s1 []func(a, b int) int
type s2 []map[string]struct{}
type c1 chan<- map[string]int

func (w WatchSet) Add(c <-chan struct{}) {
	if w != nil {
		w[c] = struct{}{}
	}
}

func main() {
	w := WatchSet{}
	c := make(chan struct{})
	w.Add(c)
	w.Add(c)
	_, ok := w[c]
	fmt.Println(len(w), ok)
	d := make(chan int, 1)
	ss := sendSet{d: func(a, b int) (int, error) { return a * b, nil }}
	for k, v := range ss {
		n, err := v(3, 4)
		k <- n
		fmt.Println(<-d, err)
	}
	x := m2{{1, 2}: {"a": 5}}
	fmt.Println(x[[2]int{1, 2}]["a"], x)
	fmt.Println(s1{func(a, b int) int { return a - b }}[0](5, 2), s2{{"z": {}}})
	e := make(chan map[string]int, 1)
	c1(e) <- map[string]int{"k": 1}
	fmt.Println(<-e)
}

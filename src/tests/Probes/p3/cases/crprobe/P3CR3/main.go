package main

import "fmt"

type lener interface {
	~[]int
	Len() int
}

type ints []int

func (s ints) Len() int { return len(s) }

func overSlice[S ~[]int](s S) (t int) {
	for _, v := range s {
		t += v
	}
	return
}

func overArray[A ~[3]int](a A) (t int) {
	for i, v := range a {
		t += i + v
	}
	return
}

func overMap[M ~map[string]int](m M) (t int) {
	for _, v := range m {
		t += v
	}
	return
}

func overChan[C ~chan int](c C) (t int) {
	for v := range c {
		t += v
	}
	return
}

func overRecv[C ~<-chan int](c C) (t int) {
	for v := range c {
		t += v
	}
	return
}

func overInt[N ~int](n N) (t int) {
	for i := range n {
		t += int(i)
	}
	return
}

func overByte[N ~uint8](n N) (t int) {
	for i := range n {
		t += int(i)
	}
	return
}

func overString[S ~string](s S) (t int) {
	for _, r := range s {
		t += int(r)
	}
	return
}

func overMethods[S lener](s S) (t int) {
	for _, v := range s {
		t += v + s.Len()
	}
	return
}

func main() {
	c := make(chan int, 2)
	c <- 1
	c <- 2
	close(c)
	r := make(chan int, 1)
	r <- 5
	close(r)
	fmt.Println(overSlice([]int{1, 2}), overArray([3]int{1, 2, 3}), overMap(map[string]int{"a": 4}), overChan(c), overRecv((<-chan int)(r)))
	fmt.Println(overInt(4), overByte(uint8(3)), overString("ab"))
	fmt.Println(overMethods(ints{1, 2}))
}

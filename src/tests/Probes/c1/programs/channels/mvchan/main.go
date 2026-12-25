package main

import (
	"fmt"
	"reflect"
)

type a struct{ v int }

func (r *a) get(c chan int) <-chan int { return c }

func (r a) put(c <-chan int) [2]int { return [2]int{r.v} }

type b[V any] struct{ v V }

func (r *b[V]) get(c chan V) <-chan V { return c }

func free(c chan int) <-chan int { return c }

func main() {
	x, y := a{1}, b[int]{2}
	fmt.Printf("%T\n%T\n%T\n%T\n%T\n", x.get, y.get, (*a).get, a.put, free)
	fmt.Println(reflect.TypeOf(x.get).Out(0).ChanDir(), reflect.TypeOf(x.get) == reflect.TypeOf(free))
	fmt.Printf("%T\n", x.put)
	switch any(x.get).(type) {
	case func(chan int) <-chan int:
		fmt.Println("right")
	case func(chan int) chan int:
		fmt.Println("wrong")
	default:
		fmt.Println("none")
	}
}

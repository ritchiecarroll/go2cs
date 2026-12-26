package main

import (
	"fmt"
	"reflect"
)

type S struct {
	A map[string]<-chan int
	B []<-chan int
	C *<-chan int
	D map[string]chan<- [3]int
	E [2]<-chan int
	F func(<-chan int) chan<- int
	G <-chan <-chan int
	H map[string]<-chan [3]int
	I []chan<- [3]int
}

func main() {
	full := S{A: map[string]<-chan int{}, B: []<-chan int{}, D: map[string]chan<- [3]int{}, H: map[string]<-chan [3]int{"a": nil}, I: []chan<- [3]int{nil}}
	for _, s := range []S{{}, full} {
		v := reflect.ValueOf(s)
		for i := 0; i < v.NumField(); i++ {
			fmt.Println(v.Type().Field(i).Name, v.Type().Field(i).Type, v.Field(i).Type())
			fmt.Printf("  %T\n", v.Field(i).Interface())
		}
	}
	fmt.Printf("%T %T %T\n", full.A, full.H, full.I)
	fmt.Println(reflect.TypeFor[map[string]<-chan int](), reflect.TypeFor[map[string]<-chan [3]int]())
}

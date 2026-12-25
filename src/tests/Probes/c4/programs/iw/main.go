package main

import (
	"fmt"
	"os"
)

var c = make(chan int, 9)

func rows(yield func(int) bool) {
	done := false
	defer func() {
		if done {
			fmt.Print(" commit")
		} else {
			fmt.Print(" rollback")
		}
	}()
	for i := range 3 {
		if !yield(i) {
			break
		}
	}
	done = true
}

func rows2(yield func(int) bool) {
	done := false
	defer func() { fmt.Print(" ", done) }()
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
	done = true
}

func main() {
	for range 9 {
		c <- 1
	}
	func() {
		defer func() { fmt.Println(" |", recover()) }()
		for range rows {
			<-c
			panic("p")
		}
	}()
	func() {
		defer func() { fmt.Println(" |", recover()) }()
		for v := range rows {
			func() {
				<-c
				panic(v)
			}()
		}
	}()
	func() {
		defer func() { fmt.Println(" |", recover()) }()
		rows(func(v int) bool {
			<-c
			panic("p")
			return true
		})
	}()
	func() {
		defer func() { fmt.Println(" |", recover()) }()
		for range rows2 {
			<-c
			panic("p")
		}
	}()
	if len(os.Args) == 1 {
		for range rows {
			<-c
			panic("last")
		}
	}
}

package main

import "fmt"

type printer interface {
	Println(v ...any)
	Note(v ...any)
}

type rec struct{}

func (rec) Println(v ...any) { rec{}.Note(v...) }

func (rec) Note(v ...any) {
	for _, x := range v {
		s, ok := x.(string)
		fmt.Printf("%T %v %q; ", x, ok, s)
	}
	fmt.Println()
}

func main() {
	var l printer = rec{}
	l.Println("local", 6)
	l.Note("note", 7)
	r := rec{}
	r.Println("struct", 8)
	p := &r
	p.Note("pointer", 9)
	f := l.Println
	f("value", 10)
}

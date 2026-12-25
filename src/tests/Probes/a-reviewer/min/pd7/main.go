package main

import (
	"fmt"

	"pd7/lib"
)

type o1 struct{ ID int }
type o2 struct{ o1 }
type o3 struct{ o2 }
type o4 struct{ o3 } // ID four levels down in a struct that embeds o4

type a struct {
	lib.Pub
	o4
}

type b struct {
	lib.PubDef
	o4
}

type c struct {
	lib.PubOpen
	o4
}

func main() {
	{
		v := a{lib.NewPub(), o4{o3{o2{o1{9}}}}}
		fmt.Println("a by value read", v.ID)
		v.ID = 10
		fmt.Println("a by value write", v.Pub.Get(), v.o4.ID)
		q := &v
		fmt.Println("a pointer read", q.ID)
		q.ID = 11
		fmt.Println("a pointer write", v.Pub.Get(), v.o4.ID)
	}
	{
		v := b{lib.NewPubDef(), o4{o3{o2{o1{9}}}}}
		fmt.Println("b by value read", v.ID)
		v.ID = 20
		fmt.Println("b by value write", v.PubDef.Get(), v.o4.ID)
		q := &v
		fmt.Println("b pointer read", q.ID)
		q.ID = 21
		fmt.Println("b pointer write", v.PubDef.Get(), v.o4.ID)
	}
	{
		v := c{lib.NewPubOpen(), o4{o3{o2{o1{9}}}}}
		fmt.Println("c by value read", v.ID)
		v.ID = 30
		fmt.Println("c by value write", v.PubOpen.Get(), v.o4.ID)
		q := &v
		fmt.Println("c pointer read", q.ID)
		q.ID = 31
		fmt.Println("c pointer write", v.PubOpen.Get(), v.o4.ID)
	}
}

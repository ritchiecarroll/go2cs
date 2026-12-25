package main

import (
	"fmt"
	"reflect"
)

type Node struct {
	k Kids
	h Holder
}

type Kids struct {
	Kids []Node
	n    int
}

type Holder struct {
	M map[string][2]Node
	P map[[2]int]Node
}

type GNode[T any] struct{ g GKids[T] }

type GKids[T any] struct {
	GKids []GNode[T]
	v     T
}

func main() {
	var k Kids
	k.Kids = append(k.Kids, Node{})
	p := &k
	q := &p.Kids
	fmt.Println(len(*q), len(k.Kids))
	fmt.Println(reflect.TypeOf(Holder{}).Field(0).Type, reflect.TypeOf(Holder{}).Field(1).Type)
	fmt.Println(reflect.TypeOf(k).Field(0).Name, reflect.TypeOf(k).Field(0).Type)
	g := GKids[int]{v: 3}
	fmt.Println(reflect.TypeOf(g).Field(0).Name, reflect.TypeOf(g).Field(0).Type)
	fmt.Printf("%v\n", g)
	fmt.Println(reflect.DeepEqual(g, GKids[int]{v: 3}))
}

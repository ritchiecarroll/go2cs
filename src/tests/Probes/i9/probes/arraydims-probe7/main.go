package main

import (
	"encoding/json"
	"fmt"
)

// probe7: the NON-reflect and decoder routes into MakeSizedArray for a named array element.
// a/b: a type parameter's zero value and new(T) with T = [2]quad (GoArrayZero.Of / New).
// c: json decoding into a nil *[2]quad field (the decoder's reflect.New of the pointee).

type quad [4]int32

func zero[T any]() T { var z T; return z }
func alloc[T any]() *T { return new(T) }

type holder struct{ P *[2]quad }

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	z := zero[[2]quad]()
	fmt.Println("a: zero[[2]quad]", len(z), len(z[0]), len(z[1]), z)
	p := alloc[[2]quad]()
	p[1][3] = 7
	fmt.Println("b: alloc[[2]quad]", len(*p), len(p[0]), *p)
	var h holder
	err := json.Unmarshal([]byte(`{"P":[[1,2,3,4],[5,6,7,8]]}`), &h)
	fmt.Println("c: json into *[2]quad", err, *h.P)
}

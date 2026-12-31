package main

import (
	"fmt"
	"reflect"
)

// The arrays of these structs are all blank, or below a blank field.
type words [2]uint16

type pad struct {
	a int
	_ [2]int
}

type grid struct {
	a int
	_ [2][3]byte
	_ [0]func()
	_ words
	_ [2]*int
}

type overStruct struct {
	a int
	_ sized
	_ [2]sized
}

type padHolder struct {
	p    pad
	list []pad
}

type padEmbed struct {
	pad
	n int
}

type padOf[T any] struct {
	v T
	_ [2]int
	_ sized
}

func namedPad() (p pad) { return }

func zeroOf[T any]() (z T) { return }

// blankZeros prints zero values that no constructor of the converted code built, beside ones that one did.
func blankZeros() {
	var p pad
	fmt.Println(p, &p, pad{}, *new(pad), namedPad(), zeroOf[pad]())
	fmt.Printf("%v %+v %#v\n", p, p, p)

	var g grid
	fmt.Printf("%v %+v\n", g, &g)

	var o overStruct
	fmt.Printf("%v %+v\n", o, &o)

	var h padHolder
	h.list = make([]pad, 1, 3)
	h.list = append(h.list[:1], pad{a: 4})
	fmt.Printf("%v %+v\n", h, &h)

	var e padEmbed
	var pads [2]pad
	fmt.Println(e, pads, map[string]pad{"a": {a: 1}}["b"], map[string]pad{"a": p})

	var of padOf[string]
	fmt.Printf("%v %+v\n", of, zeroOf[padOf[pad]]())

	anon := struct {
		n int
		_ [2]bool
	}{n: 3}
	var anonZero struct {
		n int
		_ [2]bool
	}
	fmt.Println(anon, anonZero)

	fmt.Println(reflect.DeepEqual(p, pad{}), reflect.DeepEqual(&p, new(pad)), reflect.DeepEqual(o, overStruct{}), reflect.DeepEqual(p, pad{a: 1}))
	fmt.Println(reflect.DeepEqual(h, padHolder{list: []pad{{}, {a: 4}}}), p == pad{}, any(p) == any(pad{}))

	var q, r pad
	f := reflect.ValueOf(&q).Elem().Field(1)
	fmt.Println(f.Len(), f.Index(1).Int(), f.CanAddr(), f.CanSet(), f.IsZero(), reflect.ValueOf(r).Field(1).Len(), reflect.ValueOf(q).IsZero())
	fmt.Println(reflect.New(reflect.TypeOf(o)).Elem(), reflect.Zero(reflect.TypeOf(p)))

	c := q
	q.a = 9
	fmt.Println(q, c, q == c, len(map[pad]int{q: 1, c: 2, r: 3}))
}

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

type quad [4]int32
type P *[4]int
type P2 P
type Plain[T any] struct{ V T }
type PA[T any] struct{ A [2]T }
type S struct{ F func([7]byte) }

func (S) M([2]int) (r [3]int) { return }

type GS[T any] [][3]T
type SF []func([2]int)
type MV map[string]map[[2]int]bool
type FR func() [3]int
type PF struct{ F []map[[2]int]bool }
type FF struct{ F func() [4]int16 }
type Item struct{}
type PM *map[[2]int32]bool

func tf[T any]() reflect.Type       { return reflect.TypeFor[T]() }
func to[T any](v T) reflect.Type    { return reflect.TypeOf(v) }
func ty(n string, f func() reflect.Type) { try(n, func() { t := f(); fmt.Println(n, t); fmt.Println(n, t.Len()) }) }

func main() {
	ty("tf", func() reflect.Type { return tf[[4]int]() })
	ty("tfquad", func() reflect.Type { return reflect.TypeFor[[2]quad]() })
	ty("tfdirect", func() reflect.Type { return reflect.TypeFor[[4]int]() })
	ty("p2", func() reflect.Type { var q P2; return reflect.TypeOf(q).Elem() })
	ty("p1", func() reflect.Type { var q P; return reflect.TypeOf(q).Elem() })
	ty("nilsl", func() reflect.Type { var s [][4]int32; return to(s).Elem() })
	ty("nilsldirect", func() reflect.Type { var s [][4]int32; return reflect.TypeOf(s).Elem() })
	ty("slptr", func() reflect.Type { return reflect.TypeOf(append([]*[4]int{}, nil)).Elem().Elem() })
	ty("arrptr", func() reflect.Type { return reflect.TypeOf([2]*[4]int{}).Elem().Elem() })
	ty("nilmap", func() reflect.Type { var m map[string][4]int; return to(m).Elem() })
	ty("mapkey", func() reflect.Type { return reflect.TypeFor[[]map[[2]int]bool]().Elem().Key() })
	ty("mapkey2", func() reflect.Type { var m map[[2]int]bool; return reflect.TypeOf(&m).Elem().Key() })
	ty("pm", func() reflect.Type { var pm PM; return reflect.TypeOf(pm).Elem().Key() })
	ty("plain", func() reflect.Type { return reflect.TypeOf(Plain[[3]int]{}).Field(0).Type })
	ty("pa", func() reflect.Type { return reflect.TypeOf(PA[[3]int]{}).Field(0).Type.Elem() })
	ty("sfld", func() reflect.Type { return reflect.TypeOf(S{}).Field(0).Type.In(0) })
	ty("gptr", func() reflect.Type { var g func([8]byte); return reflect.TypeOf(&g).Elem().In(0) })
	ty("mval", func() reflect.Type { return reflect.TypeOf(S{}.M).In(0) })
	ty("mexp", func() reflect.Type { return reflect.TypeOf(S.M).In(1) })
	ty("fsl", func() reflect.Type { return reflect.TypeOf(func([][2]int) {}).In(0).Elem() })
	ty("fvar", func() reflect.Type { return reflect.TypeOf(func(...[2]int) {}).In(0).Elem() })
	ty("fmapk", func() reflect.Type { return reflect.TypeOf(func(map[[2]int]bool) {}).In(0).Key() })
	ty("nilf", func() reflect.Type { var f func([2]int); return reflect.TypeOf(f).In(0) })
	ty("gs", func() reflect.Type { return reflect.TypeFor[GS[int]]().Elem() })
	ty("gsv", func() reflect.Type { return reflect.TypeOf(GS[int]{}).Elem() })
	ty("sf", func() reflect.Type { return reflect.TypeFor[SF]().Elem().In(0) })
	ty("mv", func() reflect.Type { return reflect.TypeFor[MV]().Elem().Key() })
	ty("out", func() reflect.Type { return reflect.TypeOf(func() (r [3]int) { return }).Out(0) })
	ty("frv", func() reflect.Type { return reflect.TypeOf(FR(func() (r [3]int) { return })).Out(0) })
	ty("ftf", func() reflect.Type { return reflect.TypeFor[func() [3]int]().Out(0) })
	ty("frtf", func() reflect.Type { return reflect.TypeFor[FR]().Out(0) })
	ty("nilout", func() reflect.Type { var g func() [3]int; return reflect.TypeOf(g).Out(0) })
	ty("ffld", func() reflect.Type { return reflect.TypeOf(FF{}).Field(0).Type.Out(0) })
	ty("slf", func() reflect.Type { return reflect.TypeOf([]func() [2]int{nil}).Elem().Out(0) })
	ty("ff2", func() reflect.Type { return reflect.TypeFor[func() func() [2]int]().Out(0).Out(0) })
	ty("inTF", func() reflect.Type { return reflect.TypeFor[func([3]int)]().In(0) })
	ty("ptrs", func() reflect.Type { var s [][4]int; return reflect.TypeOf(&s).Elem().Elem() })
	ty("mapempty", func() reflect.Type { return reflect.TypeOf(map[string][4]int{}).Elem() })
	ty("funcof", func() reflect.Type { return reflect.FuncOf([]reflect.Type{reflect.TypeFor[[][2]int]()}, nil, false).In(0).Elem() })
	fmt.Println(reflect.TypeOf(S{}.M))
	{
		p := Plain[<-chan *Item]{}
		fmt.Printf("%T\n%#v\n", p, p)
		fmt.Println(reflect.TypeOf(p).Field(0).Type, reflect.ValueOf(p).Field(0).Type())
		p.V = make(chan *Item)
		fmt.Printf("%T %v\n", p.V, reflect.TypeOf(p.V))
	}
	{
		var s []map[[2]int]bool
		fmt.Println("nilslmap", reflect.TypeOf(s) == reflect.TypeOf(PF{}).Field(0).Type, reflect.TypeOf(s))
		fmt.Println("emptyslmap", reflect.TypeOf([]map[[2]int]bool{}) == reflect.TypeOf(PF{}).Field(0).Type)
		try("nilslmaplen", func() { fmt.Println("nilslmaplen", reflect.TypeOf(s).Elem().Key().Len()) })
		var pf PF
		reflect.ValueOf(&pf).Elem().Field(0).Set(reflect.ValueOf(s))
		fmt.Println(reflect.TypeOf([2]map[[4]int]bool{}))
	}
	{
		fmt.Println(reflect.TypeOf(map[string]<-chan int{}), reflect.TypeOf([]<-chan int{}), reflect.TypeOf([1]<-chan int{}))
		ch := make(chan int, 1)
		var recv <-chan int = ch
		fmt.Println(reflect.TypeOf(recv))
		m := map[string]<-chan int{"a": recv}
		e := reflect.ValueOf(m).MapIndex(reflect.ValueOf("a"))
		fmt.Println(e.Type(), e.CanConvert(reflect.TypeOf(ch)))
		e = reflect.ValueOf(e.Interface())
		fmt.Println("ask again", e.Type(), e.CanConvert(reflect.TypeOf(ch)))
		try("setmap", func() { reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(recv)); fmt.Println("setmap", len(m)) })
		s := []<-chan int{recv}
		try("append", func() { fmt.Println("append", reflect.Append(reflect.ValueOf(s), reflect.ValueOf(recv)).Len()) })
		try("set", func() { reflect.ValueOf(s).Index(0).Set(reflect.ValueOf(recv)); fmt.Println("set") })
		try("send", func() { c := make(chan (<-chan int), 1); reflect.ValueOf(c).Send(reflect.ValueOf(recv)); fmt.Println("send") })
		try("call", func() { reflect.ValueOf(func(c <-chan int) { fmt.Println("call") }).Call([]reflect.Value{reflect.ValueOf(recv)}) })
	}
	try("gob", func() {
		var b bytes.Buffer
		var s [][4]int32
		fmt.Println("gob", gob.NewEncoder(&b).Encode(s))
		func() { type X[T any] struct{}; }()
		genc(s)
	})
	try("gobdec", func() {
		var b bytes.Buffer
		gob.NewEncoder(&b).Encode([][4]int32{{1, 2, 3, 4}})
		var s [][4]int32
		fmt.Println("gobdec", gob.NewDecoder(&b).Decode(&s), s)
	})
	try("canconv", func() { fmt.Println("canconv", reflect.ValueOf([]int{1, 2, 3}).CanConvert(tf[[5]int]())) })
	try("canconv2", func() { fmt.Println("canconv2", reflect.ValueOf([]int{1, 2, 3}).CanConvert(reflect.TypeOf([5]int{}))) })
}

func genc[T any](v T) { var b bytes.Buffer; fmt.Println("genc", gob.NewEncoder(&b).Encode(v)) }

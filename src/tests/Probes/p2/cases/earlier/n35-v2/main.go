package main

import (
	"fmt"

	"vprobe/lib"
)

func main() {
	n := lib.Named{N: "n"}
	fmt.Println("I value", lib.Call(n))
	fmt.Println("I pointer", lib.Call(&n))
	fmt.Println("I holds", lib.Call(lib.NewHolds("h")))
	fmt.Println("I holdsptr", lib.Call(lib.NewHoldsPtr()))
	fmt.Println("I holdsval", lib.Call(&lib.HoldsVal{}))
	fmt.Println("I counter", lib.Call(lib.NewCounter()))
	fmt.Println("I deep", lib.Call(lib.Deep{lib.NewHolds("d")}))
	fmt.Println("I deepnamed", lib.Call(lib.DeepNamed{lib.Wrapped{n}}))
	fmt.Println("I deep ptr", lib.Call(&lib.Deep{lib.NewHolds("d")}))
	fmt.Println("I gen", lib.Call(lib.Gen[int]{}))
	fmt.Println("I gen ptr", lib.Call(&lib.Gen[string]{}))
	fmt.Println("I genholds", lib.Call(lib.GenHolds[int]{}))
	fmt.Println("I list", lib.Call(lib.List{"a"}))
	fmt.Println("I fn", lib.Call(lib.Fn(func() string { return "f" })))
	fmt.Println("I def", lib.Call(lib.Def(lib.NewHolds("def"))))
	fmt.Println("i value", lib.Use(n))
	fmt.Println("i pointer", lib.Use(&n))
	fmt.Println("i holds", lib.Use(lib.NewHolds("h")))
	fmt.Println("i holdsptr", lib.Use(lib.NewHoldsPtr()))
	fmt.Println("i holdsval", lib.Use(&lib.HoldsVal{}))
	fmt.Println("i counter", lib.Use(lib.NewCounter()))
	fmt.Println("i deep", lib.Use(lib.Deep{lib.NewHolds("d")}))
	fmt.Println("i deepnamed", lib.Use(lib.DeepNamed{lib.Wrapped{n}}))
	fmt.Println("i gen", lib.Use(lib.Gen[int]{}))
	fmt.Println("i list", lib.Use(lib.List{"a"}))
	fmt.Println("i fn", lib.Use(lib.Fn(func() string { return "f" })))
	fmt.Println("i def", lib.Use(lib.Def(lib.NewHolds("def"))))
	fmt.Println("opt struct", lib.New(lib.WithName{"x"}))
	fmt.Println("opt func", lib.New(lib.OptFunc(func(o *lib.Opts) { o.Name = "y" })))
	fmt.Println("Opt struct", lib.NewE(lib.WithName{"x"}))
	fmt.Println("Opt func", lib.NewE(lib.OptFunc(func(o *lib.Opts) { o.Name = "y" })))
	fmt.Println("cell", lib.Get[int](lib.Cell[int]{7}))
	var np *lib.Named
	defer func() { fmt.Println(recover()) }()
	fmt.Println("nil", lib.Use(np))
}

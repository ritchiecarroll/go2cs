package main

import (
	"errors"
	"fmt"
	"time"
)

type T struct{ n int }
type Ps []*T
type Ifs []any
type Errs []error
type Rows [][]int
type Ms []map[string]int
type Fns []func() int
type Chs []chan int
type Ds []time.Duration
type I8s []int8
type Cs []complex128
type F32s []float32
type F64s []float64
type Ints []int
type Bs []byte
type Name string
type Names []Name
type Flag bool
type Flags []Flag
type Color int
type Colors []Color

const (
	Red Color = iota
	Green
	Blue
)
const k = 3
const big = 1 << 40
const half = 0.5
const word = "w"
const yes = true
const letter = 'x'

func main() {
	var ps Ps
	ps = append(ps, nil)
	ps = append(ps, nil, &T{1})
	fmt.Println(len(ps), ps[0] == nil, ps[1] == nil, ps[2].n)
	var ifs Ifs
	ifs = append(ifs, nil)
	ifs = append(ifs, nil, 1, "s", 1.5, 'a', k, half, word, yes, letter, big)
	fmt.Println(len(ifs), ifs[0] == nil, ifs)
	for _, e := range ifs[2:] {
		fmt.Printf("%T ", e)
	}
	fmt.Println()
	var errs Errs
	errs = append(errs, nil)
	errs = append(errs, nil, errors.New("e"))
	fmt.Println(len(errs), errs[0] == nil, errs[2])
	var rows Rows
	rows = append(rows, nil)
	rows = append(rows, nil, []int{1})
	fmt.Println(len(rows), rows[0] == nil, rows[1] == nil, rows[2])
	var ms Ms
	ms = append(ms, nil)
	ms = append(ms, nil, map[string]int{"a": 1})
	fmt.Println(len(ms), ms[0] == nil, ms[2])
	var fns Fns
	fns = append(fns, nil)
	fns = append(fns, nil, func() int { return k })
	fmt.Println(len(fns), fns[0] == nil, fns[2]())
	var chs Chs
	chs = append(chs, nil)
	chs = append(chs, nil, make(chan int))
	fmt.Println(len(chs), chs[0] == nil, chs[2] == nil)
	var ds Ds
	ds = append(ds, 1.5e9)
	ds = append(ds, 1e3, 3/2, 3.0/2*2, k, big, time.Second/2, 2*time.Hour)
	fmt.Println(ds)
	var i8 I8s
	i8 = append(i8, -1)
	i8 = append(i8, -128, 1-2, 127, -k, letter-'x')
	fmt.Println(i8)
	var cs Cs
	cs = append(cs, 1)
	cs = append(cs, 2i, 1+2i, k, half, 'a')
	fmt.Println(cs)
	var f32 F32s
	f32 = append(f32, 1.0/3)
	f32 = append(f32, 16777217, half, k, 1e-3, big)
	fmt.Println(f32)
	var f64 F64s
	f64 = append(f64, k)
	f64 = append(f64, big)
	f64 = append(f64, half, k/2, k/2.0, letter)
	fmt.Println(f64)
	var ints Ints
	ints = append(ints, k)
	ints = append(ints, big, letter, k/2, len("abc"), cap(ints), int(Blue))
	fmt.Println(ints)
	var bs Bs
	bs = append(bs, "x"[0])
	bs = append(bs, word[0], letter, k, 'a'+k, "xyz"[1]+1)
	fmt.Println(bs, string(bs))
	var ns Names
	ns = append(ns, word)
	ns = append(ns, word+"!", "a"+"b", Name(word), "")
	fmt.Println(ns, len(ns))
	var fl Flags
	fl = append(fl, yes)
	fl = append(fl, !yes, k > 2, yes && k < 2, Flag(yes))
	fmt.Println(fl)
	var cl Colors
	cl = append(cl, Blue)
	cl = append(cl, Red, 1, k, Green+1, 2-1)
	fmt.Println(cl)
}

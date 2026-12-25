package main

import (
	"fmt"
	"image"
	"time"
)

type Pts []struct{ X, Y int }
type Ws [][]time.Weekday
type Days []time.Weekday
type Ptrs []*image.Point
type PP *image.Point
type Arr2 [][2]image.Point
type Seg [2]image.Point
type Maps []map[string][]int
type MM map[string][]int
type Chs []<-chan int
type RC <-chan int

func main() {
	var pts Pts
	p := image.Point{X: 1, Y: 2}
	pts = append(pts, p, image.Pt(3, 4))
	p.X = 9
	fmt.Println(pts, p)
	var ws Ws
	d := Days{time.Monday}
	ws = append(ws, d, Days(nil))
	d[0] = time.Friday
	fmt.Println(ws, ws[1] == nil)
	var ptrs Ptrs
	var pp PP = &p
	var np PP
	ptrs = append(ptrs, pp, np)
	pp.Y = 20
	fmt.Println(*ptrs[0], ptrs[1] == nil)
	var a2 Arr2
	s := Seg{{1, 1}, {2, 2}}
	a2 = append(a2, s)
	s[0].X = 50
	fmt.Println(a2, s)
	var maps Maps
	m := MM{"k": {1}}
	var nm MM
	maps = append(maps, m, nm)
	m["k"][0] = 2
	m["j"] = nil
	fmt.Println(maps[0], len(maps[0]), maps[1] == nil)
	var chs Chs
	ch := make(chan int, 1)
	var rc RC = ch
	var nrc RC
	chs = append(chs, rc, nrc, ch)
	ch <- 3
	fmt.Println(<-chs[0], chs[1] == nil, len(chs))
}

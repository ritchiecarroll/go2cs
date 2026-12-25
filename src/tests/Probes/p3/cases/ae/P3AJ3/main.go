package main

import "fmt"

type C chan int
type RChs []<-chan int
type SChs []chan<- int
type Shape interface{ Area() float64 }
type Sq struct{ s float64 }
type Shapes []interface{ Area() float64 }
type H func(int) int
type Hs []func(int) int

func (q Sq) Area() float64  { return q.s * q.s }
func (q *Sq) Grow()         { q.s++ }
func double(x int) int      { return 2 * x }
func pick(h H) func(int) int { return h }

func main() {
	c := make(C, 1)
	var nc C
	var rc RChs
	rc = append(rc, c)
	rc = append(rc, nc, c)
	c <- 5
	fmt.Println(len(rc), <-rc[0], rc[1] == nil, rc[2] == nil)
	var sc SChs
	sc = append(sc, c)
	sc[0] <- 7
	fmt.Println(<-c)

	var shs Shapes
	q := Sq{2}
	var sh Shape = q
	var nsh Shape
	shs = append(shs, q)
	shs = append(shs, &q, sh, nsh)
	q.Grow()
	fmt.Println(len(shs), shs[0].Area(), shs[1].Area(), shs[2].Area(), shs[3] == nil)

	var hs Hs
	var h H = double
	var nh H
	hs = append(hs, h)
	hs = append(hs, nh, double, pick(h), func(x int) int { return x + 1 })
	fmt.Println(len(hs), hs[0](2), hs[1] == nil, hs[2](3), hs[3](4), hs[4](5))
}

package main

import (
	"fmt"
	"math"
	"os"
	"time"
)

type Mode string
type pt struct{ x, y int }

const local = "loc"
const md Mode = "m"
const big = 1 << 40
const fl = 2.5

var pv = 7
var ps = pt{1, 2}
var perr = os.ErrNotExist

func w(c chan int, args ...any) { fmt.Println(args...); c <- 1 }
func ws(c chan int, s string)   { c <- len(s) }
func wm(c chan int, m Mode)     { c <- len(m) }
func wf(c chan int, f float64)  { c <- int(f) }
func wi(c chan int, i int)      { c <- i }
func wd(c chan int, d time.Duration, m time.Month) { c <- int(d) + int(m) }
func wp(c chan int, p pt)       { c <- p.x }
func we(c chan int, e error)    { c <- 1 }
func wn(c chan int, p *pt, f func()) { c <- 1 }

func main() {
	c := make(chan int)
	go ws(c, time.RFC3339)
	go ws(c, local+"x")
	go ws(c, "lit")
	go wm(c, md)
	go wm(c, "on")
	go wf(c, math.Pi)
	go wf(c, fl*2)
	go wi(c, big)
	go wi(c, math.MaxInt8+1)
	go wi(c, pv)
	go wi(c, pv+1)
	go wd(c, time.Hour+time.Minute, time.March)
	go wp(c, ps)
	go wp(c, pt{3, 4})
	go we(c, perr)
	go we(c, os.ErrNotExist)
	go wn(c, nil, nil)
	go wi(c, len(local))
	go wi(c, int(time.Second))
	go wi(c, os.Getpid())
	for i := 0; i < 20; i++ {
		<-c
	}
}

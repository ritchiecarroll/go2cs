package main

import (
	"fmt"
	"time"
)

type My int8
type T struct{ N int }

func (t T) M(v ...byte)              { fmt.Println("M", t.N, v) }
func (t T) O(b byte, m My, u uint16) { fmt.Println("O", t.N, b, m, u) }
func (t T) D(d ...time.Duration)     { fmt.Println("D", t.N, d) }
func (t T) S(v ...My)                { fmt.Println("S", t.N, v) }
func (t T) F(v ...float32)           { fmt.Println("F", t.N, v) }
func (t T) R(v ...rune)              { fmt.Println("R", t.N, v) }
func (t T) A(v ...any)               { fmt.Printf("A %d %v %T %T\n", t.N, v, v[0], v[1]) }

const c8 byte = 8
const m8 My = 3
const f32 float32 = 0.5
const u16 uint16 = 700

type I interface {
	M(v ...byte)
	O(b byte, m My, u uint16)
	D(d ...time.Duration)
	S(v ...My)
	F(v ...float32)
	R(v ...rune)
	A(v ...any)
}

func main() {
	t := T{1}
	var i I = t
	b := byte(5)
	n := 3
	func() { defer t.M(c8+1, c8<<1, 9-c8, b+1, byte(n)+c8) }()
	func() { defer i.M(c8+1, c8<<1, b+1, byte(n), c8|1) }()
	func() { defer t.O(c8*2, m8+1, u16+1) }()
	func() { defer i.O(c8*2, -m8, u16<<2) }()
	func() { defer t.D(time.Second, 2*time.Second, 1500, time.Duration(n)*time.Millisecond) }()
	func() { defer i.D(3*time.Second+5, 7) }()
	func() { defer t.S(m8+1, -m8, m8<<1, My(n)+1) }()
	func() { defer i.S(m8 + 1) }()
	func() { defer t.F(f32+1, f32*2, -f32, float32(n)/2) }()
	func() { defer i.F(f32 + 1) }()
	func() { defer t.R('a'+rune(n), 'b'-32) }()
	func() { defer t.A(c8+1, m8+1) }()
	func() { defer i.A(f32+1, 2*time.Second) }()
	func() { defer i.A(b+1, u16+1) }()
	func() { defer i.M(1, c8<<3, (c8<<1)|1, c8>>1, c8/3) }()
	func() { defer i.O(c8<<1, m8<<1, u16>>1) }()
	func() { defer i.S(1, m8<<1, -m8, -(m8 + 1)) }()
	done := make(chan bool)
	go G{done}.M(c8+1, 'a')
	<-done
	go func(v ...byte) { fmt.Println("lit", v); done <- true }(c8+1, b+2)
	<-done
}

type G struct{ c chan bool }

func (g G) M(v ...byte) { fmt.Println("G", v); g.c <- true }

package main

import (
	"fmt"
	"io"
	"strings"
)

type Speaker interface{ Speak(x int) string }
type Closer interface{ Close() string }
type SC interface {
	Speaker
	Closer
}

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog ", d.n, x) }
func (d dog) Close() string      { return "closed" }

type plain struct{ SC }

type over struct {
	SC
	id int
}

func (o *over) Close() string { return fmt.Sprint("over ", o.id) }

type body struct{ io.ReadCloser }

type body2 struct {
	io.ReadCloser
	n int
}

func (b *body2) Close() error { b.n++; return nil }

func main() {
	a := plain{dog{1}}
	fa := a.Speak
	fmt.Println(fa(1))
	o := over{dog{2}, 3}
	fo := o.Speak
	co := o.Close
	fmt.Println(fo(1), co())
	defer func(f func(int) string) { fmt.Println(f(4)) }(o.Speak)
	b := body{io.NopCloser(strings.NewReader("abc"))}
	r := b.Read
	buf := make([]byte, 2)
	fmt.Println(r(buf))
	b2 := body2{io.NopCloser(strings.NewReader("abc")), 0}
	r2 := b2.Read
	fmt.Println(r2(buf))
	fmt.Println(b2.Close(), b2.n)
}

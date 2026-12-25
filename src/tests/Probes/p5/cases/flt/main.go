package main

import "fmt"

type number interface{ sign() int }

type float float64

func (f float) sign() int { return int(f) }

type double float64

func (f double) sign() int { return int(f) }

type decimal int

func (f decimal) sign() int { return int(f) }

type object struct{ n int }

func (f object) sign() int { return f.n }

type long int64

func (f long) sign() int { return int(f) }

type char int32

func (f char) sign() int { return int(f) }

type ulong uint64

func (f *ulong) sign() int { return int(*f) }

type nint string

func (f nint) sign() int { return len(f) }

func main() {
	u := ulong(9)
	for _, n := range []number{float(1.5), double(2), decimal(3), object{4}, long(5), char(6), &u, nint("abc")} {
		fmt.Printf("%T %d ", n, n.sign())
	}
	fmt.Println()
}

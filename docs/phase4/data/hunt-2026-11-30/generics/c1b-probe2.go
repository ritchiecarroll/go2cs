package main

import "fmt"

type Str interface{ ~string }
type Bytes interface{ ~[]byte }
type Seq interface{ Str | Bytes }
type Direct interface{ ~string | ~[]byte }
type Num interface{ ~int | ~float64 }
type Num2 interface{ Num }

func lenS[T Seq](t T) int       { return len(t) }
func firstS[T Seq](t T) byte    { return t[0] }
func lenD[T Direct](t T) int    { return len(t) }
func firstD[T Direct](t T) byte { return t[0] }
func bytesS[T Seq](t T) []byte  { return []byte(t) }

func nsw[T Num2](v T) string {
	switch {
	case v == 5:
		return "five"
	case v > 5:
		return "big"
	}
	return "small"
}

func lo[T Num2](a, b T) T { return min(a, b, 3) }

func main() {
	fmt.Println(lenS("abc"), firstS([]byte("xy")), lenD("abc"), firstD("xy"), string(bytesS("q")))
	fmt.Println(nsw(5), nsw(7.5), nsw(1), lo(9, 4), lo(1.5, 8))
}

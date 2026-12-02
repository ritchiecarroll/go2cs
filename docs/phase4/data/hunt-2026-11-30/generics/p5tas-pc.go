package main

import "fmt"

type myInt int

const k = 5

func shift[S ~[]int](s S) S    { return append(s, 1<<3) }
func sum[S ~[]int](s S) S      { return append(s, k+1) }
func paren[S ~[]int](s S) S    { return append(s, (2)) }
func neg[S ~[]int](s S) S      { return append(s, -k) }
func fsum[S ~[]float64](s S) S { return append(s, k/2.0) }
func str[S ~[]string](s S) S   { return append(s, "p") }
func strs[S ~[]string](s S) S  { return append(s, "p", "q") }
func namedK[S ~[]myInt](s S) S { return append(s, k) }
func conv[S ~[]int](s S) S     { return append(s, int(7)) }
func u8sum[S ~[]uint8](s S) S  { return append(s, 'a'+1) }
func lenc[S ~[]int](s S) S     { return append(s, len("abc")) }

func plainShift(s []int) []int     { return append(s, 1<<3, k+1, (2)) }
func plainStr(s []string) []string { return append(s, "p", "q") }
func plainNamed(s []myInt) []myInt { return append(s, k, 7) }

func main() {
	fmt.Println(shift([]int{0}), sum([]int{0}), paren([]int{0}), neg([]int{0}))
	fmt.Println(fsum([]float64{0}), str([]string{"o"}), strs([]string{"o"}))
	fmt.Println(namedK([]myInt{0}), conv([]int{0}), u8sum([]uint8{0}), lenc([]int{0}))
	fmt.Println(plainShift(nil), plainStr(nil), plainNamed(nil))
}

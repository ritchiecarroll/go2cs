package main

import "fmt"

const ibig = 1<<60 + 1<<36 + 1
const tenth = 0.1

type I64 int64

func genInt[T ~int64 | ~float32]() T    { return ibig }
func genLit[T ~int64 | ~float32]() T    { return 1<<60 + 1<<36 + 1 }
func genAdd[T ~int64 | ~float32](x T) T { return x + ibig }
func genU[T ~uint64 | ~float32]() T     { return 1<<63 + 1<<39 + 1 }
func genEq[T ~int64 | ~float32](x T) bool { return x == ibig }

func main() {
	fmt.Println(genInt[int64](), genInt[I64](), genInt[float32]())
	fmt.Println(genLit[int64](), genLit[float32]())
	fmt.Println(genAdd[int64](0), genAdd[float32](0))
	fmt.Println(genU[uint64](), genU[float32]())
	fmt.Println(genEq[int64](ibig), genEq[int64](ibig-1))

	// a shift inside a float32 constant expression
	var s1 float32 = 0.1 * (1 << 3) * 0.3
	s2 := float32(1 + 1.0/(1<<24) + 1.0/(1<<60))
	var s3 float32 = 1.0/(1<<24) + 1 + 1e-18
	fmt.Println(s1, s2, s3)

	// a named constant beside a literal
	var a float32 = tenth * 0.3
	var b float32 = tenth + 0.6
	fmt.Println(a, b)
}

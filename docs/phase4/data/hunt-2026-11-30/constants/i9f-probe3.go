package main

import (
	"fmt"
	"math"
	"time"
)

const n3 = 3
const half = 0.5
const secs = 5

type Radians float64

func (r Radians) String() string { return fmt.Sprintf("%.3frad", float64(r)) }

type F32 float32
type MyI int

func kind(v any) string { return fmt.Sprintf("%T", v) }

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func ret() any { return Radians(math.Pi) / 2 }

func main() {
	fmt.Println(Radians(math.Pi)/2, Radians(math.Pi)*half, Radians(180)/math.Pi)
	fmt.Println(kind(Radians(math.Pi)/2), kind(n3*Radians(1.5)), kind(Radians(1.5)*n3), kind(Radians(n3)/2))
	fmt.Println(kind(F32(half)+F32(half)), kind(F32(n3)/2), kind(MyI(n3)+MyI(n3)))
	fmt.Println(gen(Radians(math.Pi)/2), ret(), []any{Radians(math.Pi) / 2}[0])
	m := map[string]any{"k": Radians(math.Pi) / 2}
	ch := make(chan any, 1)
	ch <- Radians(math.Pi) / 2
	fmt.Println(m["k"], <-ch)
	r := Radians(math.Pi) / 2
	var s fmt.Stringer = Radians(math.Pi) / 2
	fmt.Println(r, s, r == Radians(math.Pi)/2)
	fmt.Println(time.Duration(secs)*time.Second, kind(time.Duration(secs)*time.Second), time.Duration(half*float64(time.Second)))
	fmt.Println(float64(n3)/2, kind(float64(n3)/2), kind(float32(half)+1))
}

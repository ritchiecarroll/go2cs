package main

import "fmt"

const a1 = 0.1
const b2 = 0.2
const n3 = 3

type MyF float64

func (m MyF) Name() string { return "MyF" }

type Namer interface{ Name() string }

func take(f float64) float64 { return f }

func kind(v any) string {
	switch v.(type) {
	case MyF:
		return "MyF"
	case float64:
		return "float64"
	}
	return "other"
}

func main() {
	// unary over a parenthesized constant sum
	fmt.Println(-(a1 + b2), +(a1 + b2), (a1 + b2))
	x := -(a1 + b2)
	var y float64 = -(a1 + b2)
	fmt.Println(x, y, take(-(a1 + b2)), -(a1+b2) == -0.3)
	fmt.Println(-(a1+b2)*2, 1-(a1+b2), -(-(a1 + b2)))
	// named float type keeps its type
	q := MyF(a1) + MyF(b2)
	fmt.Printf("%T %v %s %s\n", q, q, q.Name(), kind(q))
	fmt.Printf("%T %s\n", MyF(a1)+MyF(b2), kind(MyF(a1)+MyF(b2)))
	var nm Namer = MyF(a1) + MyF(b2)
	fmt.Println(nm.Name(), kind(MyF(a1)+b2), kind(MyF(n3)/10))
	var z MyF = a1 + b2
	fmt.Printf("%T %v\n", z, z)
}

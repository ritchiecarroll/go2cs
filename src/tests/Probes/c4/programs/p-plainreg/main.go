package main

import "fmt"

type Plain interface {
	Decode() string
	Take() int
}
type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) Take() int      { return len(v.Name) }

type wrap struct{ Plain }

func (wrap) Take() int { return 99 }

type middle struct{ wrap }
type top struct {
	middle
	V
}

func main() {
	x := top{V: V{Name: "top"}}
	fmt.Println(x.Decode())
	var p Plain = x
	fmt.Println(p.Decode())
}

package main

import "fmt"

type num int

func (n num) Get() int { return int(n) }

var m = map[string]interface{ Get() int }{"a": num(1)}
var c = make(chan interface{ Get() int }, 1)
var s []interface{ Get() int }
var arr [2]interface{ Get() int }
var late map[string]interface{ Put(int) }
var p *interface{ Get() int }
var f func(interface{ Get() int }) int = func(v interface{ Get() int }) int { return v.Get() }

func main() {
	c <- num(2)
	s = append(s, num(3), m["a"])
	arr[1] = <-c
	x := s[0]
	p = &x
	fmt.Println(m["a"].Get(), s[0].Get(), arr[1].Get(), arr[0] == nil, len(late), (*p).Get(), f(num(9)))
	for k, v := range m {
		fmt.Println(k, v.Get())
	}
	fmt.Printf("%T %T\n", m, c)
}

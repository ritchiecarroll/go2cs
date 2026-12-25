package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1fC", float64(c)) }

type Pair struct{ A, B int }

type Ints []int

type Fn func(int) int

type Named map[string]int

type Arr [3]int

type Box struct{ v int }

func (b *Box) Get() int { return b.v }

func main() {
	var c any = Celsius(3)
	var p = Pair{1, 2}
	var raw = Ints{1, 2, 3}
	var fn Fn = func(x int) int { return x * 2 }
	var m = Named{"a": 7}
	var a = Arr{4, 5, 6}
	var b = &Box{9}

	if v, ok := interface{}(c).(interface{ String() string }); ok { // assert, empty-literal conversion
		fmt.Println(v.String())
	}
	fmt.Println(interface{}(c).(Celsius))                       // single assert, empty-literal conversion
	fmt.Println(interface{ String() string }(Celsius(2)).String()) // selector, anon-iface conversion
	fmt.Println(struct{ A, B int }(p).B)                          // selector, struct-literal conversion
	fmt.Println([]int(raw)[2])                                    // index, slice-literal conversion
	fmt.Println([]int(raw)[1:])                                   // slice, slice-literal conversion
	fmt.Println(map[string]int(m)["a"])                           // index, map-literal conversion
	fmt.Println(func(int) int(fn)(5))                             // call, func-literal conversion
	fmt.Println([3]int(a)[1])                                     // index, array-literal conversion
	fmt.Println((*Box)(b).Get())                                  // selector, pointer conversion
	fmt.Println((*Box)(b).v)                                      // field, pointer conversion
	fmt.Println(len([]int(raw)), [3]int(a) == [3]int{4, 5, 6})
}

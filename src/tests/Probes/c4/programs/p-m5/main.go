package main

import "fmt"

type Ev struct{ C any }

func dir(v any) string {
	if _, ok := v.(chan int); ok {
		return "chan"
	}
	if _, ok := v.(<-chan int); ok {
		return "recv"
	}
	if _, ok := v.(chan<- int); ok {
		return "send"
	}
	return "?"
}

func main() {
	ch := make(chan int, 1)
	var r <-chan int = ch
	var s chan<- int = ch
	fmt.Println("dir:", dir(ch), dir(r), dir(s), dir((<-chan int)(ch)))
	fmt.Println("eq:", any(ch) == any(r), any(r) == any(s), any(r) == any(r), Ev{ch} == Ev{r})
	m := map[any]string{ch: "bidi"}
	m[r] = "recv"
	m[s] = "send"
	fmt.Println("map:", len(m), m[ch], m[r], m[s])
	fmt.Printf("%T %T %T\n", ch, r, s)
	var v any = r
	_, a := v.(chan int)
	v = []<-chan int{r}
	_, b := v.([]chan int)
	v = func() <-chan int { return r }
	_, c := v.(func() chan int)
	v = map[string]chan<- int{}
	_, d := v.(map[string]chan int)
	fmt.Println(a, b, c, d)
	func() {
		defer func() { fmt.Println(recover()) }()
		var v any = r
		v.(chan int) <- 5
		fmt.Println("sent on a receive-only channel", <-ch)
	}()
}

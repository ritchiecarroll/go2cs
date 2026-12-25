package main

import (
	"fmt"
	"math"
	"reflect"
	"sync"
	"time"
)

type Mode string

func (m Mode) String() string { return "mode " + string(m) }
func show[T interface {
	~string
	String() string
}](v T) string {
	return v.String()
}

type hs struct{ wg sync.WaitGroup }
type inner struct{ Mark int }
type mid struct{ inner }

func (mid) Mark() string { return "m" }

type base struct{ mid }
type over struct{ base }
type top struct{ over }

func lit() {
	f := func() int { fmt.Println("deferred"); return 1 }
	defer f()
}

func more[S ~[]any](s S) S { return append(s, any("x")) }

func main() {
	fmt.Println(show(Mode("a")))
	var a, b sync.WaitGroup
	a.Add(1)
	b.Add(1)
	fmt.Println("eq", any(a) == any(b), reflect.DeepEqual(&a, &b))
	b.Add(1)
	fmt.Println("deep differ", reflect.DeepEqual(&a, &b))
	a.Done()
	b.Add(-2)
	fmt.Println("zero eq", any(a) == any(b))
	var t top
	fmt.Println(t.Mark())
	lit()
	fmt.Println(more([]any{1}))
	m := map[any]int{}
	st := time.Now()
	for i := 0; i < 20000; i++ {
		m[any(math.NaN())] = i
	}
	fmt.Println(len(m), time.Since(st) > 300*time.Millisecond)
	x, y := 5, 0
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(x/y, func() int { fmt.Println("bump"); return 1 }())
	}()
}

package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
)

var steps int

func down(n int) {
	defer func() { steps++ }()
	if n == 0 {
		panic(errors.New("bottom"))
	}
	down(n - 1)
}

func again(n int) {
	defer func() {
		if r := recover(); r != nil && n != 150 {
			panic(fmt.Sprint(r, "."))
		} else if r != nil {
			fmt.Println("stop at", n, len(fmt.Sprint(r)))
		}
	}()
	if n == 0 {
		var m map[string]int
		m["x"] = 1
	}
	again(n - 1)
}

type base struct{ name string }

func (b *base) set(s string) { b.name = s }
func (b base) get() string   { return b.name }

type left struct{ *base }
type alias = base
type right struct{ alias }
type both struct {
	left
	right
	io.Reader
}

type inner struct{ sync.Mutex }
type outer struct {
	inner
	*strings.Builder
}

type stack struct{ frames int }

func (s *stack) Error() string { return fmt.Sprint("stack ", s.frames) }

func trace(n int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			pc := make([]uintptr, 64)
			var re runtime.Error
			err = fmt.Errorf("%w; %v %v", &stack{runtime.Callers(0, pc)}, errors.As(r.(error), &re), r)
		}
	}()
	return deeper(n, make([]int, 3))
}

func deeper(n int, s []int) error {
	if n == 0 {
		_ = s[len(s)+n]
	}
	return deeper(n-1, s)
}

func main() {
	for _, n := range []int{10, 1000, 20000} {
		steps = 0
		t := time.Now()
		func() {
			defer func() { fmt.Println(n, recover(), steps, time.Since(t) < 5*time.Second) }()
			down(n)
		}()
	}
	again(150)
	b := both{left: left{&base{"l"}}, right: right{alias{"r"}}, Reader: strings.NewReader("text")}
	b.left.set("L")
	b.right.set("R")
	all, err := io.ReadAll(b)
	fmt.Println(b.left.get(), b.right.get(), b.left.name, b.right.alias.name, string(all), err)
	t := reflect.TypeOf(b)
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Println(f.Name, f.Type, f.Anonymous, f.Type.NumMethod())
	}
	fmt.Println(reflect.TypeOf(&b).NumMethod(), reflect.TypeOf(right{}).Field(0).Name)
	o := &outer{Builder: &strings.Builder{}}
	o.Lock()
	o.WriteString("w")
	fmt.Println(o.TryLock(), o.Len(), o)
	err = trace(200)
	var st *stack
	fmt.Println(errors.As(err, &st), st.frames == 64, err)
	defer func() { fmt.Println("recovered", recover()) }()
	var np *base
	fmt.Println(np.get())
}

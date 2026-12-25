package main

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
)

type boom func()

func where() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

func (b boom) Invoke()          { fmt.Println("caller", where()); b() }
func (b boom) ToString() string { return where() }
func (b *boom) Clone() string   { return func() string { return where() }() }
func (b boom) Target() (s string) {
	defer func() { recover(); s = where() }()
	panic(1)
}

type str struct{ n int }

func (s str) ToString() string        { return where() }
func (s *str) Equals() string         { return where() }
func (s str) GetHashCode() string     { return where() }
func (s str) GetType() string         { return where() }
func (s str) MemberwiseClone() string { return where() }

type gen[T any] func(T)

func (g gen[T]) Invoke() string { return where() }

type inv interface{ Invoke() }

func frames() {
	pcs := make([]uintptr, 10)
	n := runtime.Callers(1, pcs)
	fs := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fs.Next()
		if strings.HasPrefix(f.Function, "main.") {
			fmt.Println("frame", f.Function)
		}
		if !more {
			break
		}
	}
	for _, l := range strings.Split(string(debug.Stack()), "\n") {
		if strings.HasPrefix(l, "main.") {
			i := strings.LastIndex(l, "(")
			fmt.Println("stack", l[:i])
		}
	}
}

func main() {
	b := boom(frames)
	b.Invoke()
	inv(b).Invoke()
	fmt.Println(b.ToString(), b.Clone(), b.Target())
	s := str{1}
	fmt.Println(s.ToString(), s.Equals(), s.GetHashCode(), s.GetType(), s.MemberwiseClone())
	fmt.Println(gen[int](nil).Invoke())
	fmt.Println(runtime.FuncForPC(reflect.ValueOf(boom.Invoke).Pointer()).Name())
	fmt.Println(runtime.FuncForPC(reflect.ValueOf(str.ToString).Pointer()).Name())
	t := reflect.TypeOf(b)
	for i := range t.NumMethod() {
		fmt.Println(t.Method(i).Name, runtime.FuncForPC(t.Method(i).Func.Pointer()).Name())
	}
	fmt.Println(errors.New("x"))
}

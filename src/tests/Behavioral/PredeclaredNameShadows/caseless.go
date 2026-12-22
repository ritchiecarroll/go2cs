package main

import (
	"fmt"
	"reflect"
)

type 世界 struct {
	n  int
	名前 string
}

func (w 世界) 挨拶() int        { return w.n }
func (w *世界) 足す(k int)      { w.n += k }
func (w 世界) String() string { return w.名前 }

func 作る(n int) 世界 { return 世界{n, "名"} }

type 話す interface{ 挨拶() int }

type 数 int

func (c 数) 倍() 数 { return c * 2 }

type 関数 func(世界) int

func (f 関数) 呼ぶ(w 世界) int { return f(w) }

type Outer struct {
	世界
	Extra 数
}

type 箱[T any] struct{ v T }

func (b 箱[T]) 中() T { return b.v }

var 全体 = 作る(1)

const 定数 = 7

// Exported by its first letter, over a type that is not.
func Make(w 世界) 話す { return w }

func caseless() {
	w := 作る(2)
	w.足す(3)
	fmt.Println(w.挨拶(), w, 全体.n, 定数)
	var s 話す = w
	fmt.Println(s.挨拶(), Make(w).挨拶())
	o := Outer{w, 4}
	o.足す(1)
	fmt.Println(o.挨拶(), o.Extra.倍(), 関数(世界.挨拶).呼ぶ(w), 箱[int]{8}.中())
	f, _ := reflect.TypeOf(w).FieldByName("名前")
	fmt.Println(f.PkgPath != "", f.IsExported(), reflect.TypeOf(o).Field(0).IsExported())
	reflected()
}

type mixed struct{ n int }

func (m mixed) Upper() int { return m.n }
func (m mixed) lower() int { return m.n + 1 }
func (m mixed) 無() int     { return m.n + 2 }
func (m mixed) Écrit() int { return m.n + 3 }

type mixer interface {
	Upper() int
	lower() int
	無() int
}

// Reflection counts and finds exported methods alone on a concrete type, every method on an interface type, and refuses
// to call an unexported one through an interface value.
func reflected() {
	m := mixed{1}
	t := reflect.TypeOf(m)
	fmt.Println(t.NumMethod(), t.Method(0).Name, t.Method(1).Name, m.lower(), m.無())
	for _, name := range []string{"Upper", "lower", "無", "Écrit"} {
		method, ok := t.MethodByName(name)
		fmt.Println(name, ok, method.IsExported(), reflect.ValueOf(m).MethodByName(name).IsValid())
	}

	var x mixer = m
	v := reflect.ValueOf(&x).Elem()
	fmt.Println(v.Type().NumMethod())
	for i := range v.Type().NumMethod() {
		method := v.Type().Method(i)
		fmt.Println(method.Name, method.IsExported(), method.PkgPath, called(v.Method(i)))
	}
}

func called(method reflect.Value) (result string) {
	defer func() {
		if r := recover(); r != nil {
			result = fmt.Sprint("panic: ", r)
		}
	}()
	return fmt.Sprint(method.Call(nil)[0])
}

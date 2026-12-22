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
}

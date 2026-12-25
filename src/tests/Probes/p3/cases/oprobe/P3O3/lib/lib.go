// Package lib holds names without letter case beside exported ones that use them.
package lib

import "fmt"

type 世界 struct {
	N  int
	名前 string
}

func (w 世界) Exported() int  { return w.N * 2 }
func (w 世界) 挨拶() int        { return w.N + 1 }
func (w *世界) Grow(k int)    { w.N += k }
func (w 世界) String() string { return "世界(" + w.名前 + ")" }

// Exported, over a type that is not.
func Make(n int) 世界         { return 世界{n, "名"} }
func MakePtr(n int) *世界     { return &世界{n, "ptr"} }
func Many(n int) []世界       { return []世界{Make(n), Make(n + 1)} }
func ByName() map[string]世界 { return map[string]世界{"k": Make(5)} }
func Fn() func(世界) 数        { return func(w 世界) 数 { return 数(w.N) } }

type 数 int

func (c 数) Double() 数 { return c * 2 }
func (c 数) 倍() 数      { return c * 3 }

const Seven 数 = 7
const 定数 = 9

var Global = Make(3)
var 全体 = Make(4)

type 話す interface {
	挨拶() int
	Exported() int
}

func Speaker(n int) 話す { return Make(n) }

type Outer struct {
	世界
	Extra 数
	Box   箱[数]
	隠す    string
}

func NewOuter(n int) Outer { return Outer{世界: Make(n), Extra: 2, Box: 箱[数]{V: 8}, 隠す: "h"} }

type 箱[T any] struct{ V T }

func (b 箱[T]) Get() T { return b.V }

type Getter interface{ Get世界() 世界 }

func (o Outer) Get世界() 世界 { return o.世界 }

func Sum[T 話す](items ...T) (total int) {
	for _, item := range items {
		total += item.挨拶()
	}
	return
}

func Use() string { return fmt.Sprint(全体.挨拶(), 定数, Seven.倍(), 作る().N) }

func 作る() *世界 { return MakePtr(6) }

// Upper case outside ASCII, lower case outside ASCII, title case.
type Ωmega struct{ Élan, élan, ǅemal int }

func (o Ωmega) Ünï() int { return o.Élan + o.élan + o.ǅemal }

func NewΩ() Ωmega { return Ωmega{1, 2, 3} }

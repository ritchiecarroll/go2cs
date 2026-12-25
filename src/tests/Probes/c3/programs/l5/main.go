package main

type Field struct{ Rows []struct{ F1 int } }
type NamedSlice []struct{ F2 int }
type T struct{}

func (T) Method() []struct{ F3 int } { return []struct{ F3 int }{{3}} }

type Iface interface{ Get(x struct{ F4 int }) []struct{ F4 int } }
type impl struct{}

func (impl) Get(x struct{ F4 int }) []struct{ F4 int } { return []struct{ F4 int }{x} }

type Fn func() []struct{ F5 int }
type Gen[E any] struct {
	V    E
	Rows []struct{ F6 int }
}
type Nested struct{ Deep struct{ In []struct{ F7 int } } }

var OfFunc = func() []struct{ F8 int } { return []struct{ F8 int }{{8}} }
var ChanMap = map[string]chan []struct{ F9 int }{}

type Ptr struct{ P *[]struct{ G1 *struct{ Leaf int } } }
type Alias = []struct{ G2 int }

func UseAlias(a Alias) Alias { return a }

type I interface{ M() int }

func Ifs() []interface{ M() int } { return []interface{ M() int }{m{}} }

type m struct{}

func (m) M() int { return 1 }

func main() {
	first(Field{[]struct{ F1 int }{{1}}}.Rows)
	first([]struct{ F2 int }(NamedSlice{{2}}))
	first(T{}.Method())
	first(Iface(impl{}).Get(struct{ F4 int }{4}))
	first(Fn(func() []struct{ F5 int } { return []struct{ F5 int }{{5}} })())
	first(Gen[int]{Rows: []struct{ F6 int }{{6}}}.Rows)
	n := Nested{}
	n.Deep.In = append(n.Deep.In, struct{ F7 int }{7})
	first(n.Deep)
	first(OfFunc())
	ChanMap["a"] = make(chan []struct{ F9 int }, 1)
	ChanMap["a"] <- []struct{ F9 int }{{9}}
	first(<-ChanMap["a"])
	first([]struct{ G1 *struct{ Leaf int } }{{&struct{ Leaf int }{1}}})
	first(UseAlias(Alias{{2}}))
	first(Ifs())
	first(NamedSlice{{1}})
}

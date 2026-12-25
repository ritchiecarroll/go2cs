// A func type keeps the array lengths and channel directions of its signature wherever reflect meets it: one Go type is
// one reflect.Type, whether it comes from a declared func, a literal, a method value, a nil func, a struct field, a
// container's element, a pointer or a type argument. A container that finds a constructor's argument by its type, as
// dependency injection does, depends on it.
package main

import (
	"fmt"
	"reflect"
)

type (
	Hash  = func([4]byte) [2]int
	Watch = func(<-chan int, [3]int) chan<- string
	Nest  = func(func(chan<- int) [2]int) (func(<-chan int), error)
)

func hash([4]byte) (r [2]int)                                { return }
func watch(c <-chan int, n [3]int) chan<- string             { return make(chan string, cap(c)+n[2]) }
func nest(func(chan<- int) [2]int) (func(<-chan int), error) { return nil, nil }

type Module struct{ n int }

func (m *Module) Hash(k [4]byte) [2]int                                      { return [2]int{int(k[3]), m.n} }
func (m Module) Watch(c <-chan int, n [3]int) chan<- string                  { return make(chan string, m.n) }
func (m *Module) Nest(func(chan<- int) [2]int) (r func(<-chan int), e error) { return }
func (m *Module) Hasher() Hash                                               { return m.Hash }
func (m *Module) Use(h Hash, w Watch) string {
	return fmt.Sprint(h([4]byte{3: 9}), cap(w(nil, [3]int{})))
}

type App struct{ *Module }

type Watcher interface {
	Watch(<-chan int, [3]int) chan<- string
}

type Fields struct {
	H    Hash
	W, V Watch
	N    Nest
	Hs   []Hash
	Ws   map[string]Watch
	P    *Hash
	C    chan Nest
}

type Pair[T any] struct{ A, B T }

func places(name string, base reflect.Type, others ...reflect.Type) {
	fmt.Println(name, base)
	for i, t := range others {
		if t != base {
			fmt.Println("  place", i, "is another type:", t)
		}
	}
}

// declared funcs over containers of func types
func chain(hs []Hash, p *Watch, c chan Hash) (map[string][]Nest, error) { return nil, nil }
func (*Module) Chain(hs []Hash, m map[string]*Watch) []Watch            { return nil }

func two(a [2]int) int   { return 200 + a[0] }
func three(a [3]int) int { return 300 + a[0] }

// structs over func types that differ in a length alone: StructOf finds the written struct of the same type, and a func
// read from a field keeps its own type
func structs() {
	written2, written3 := reflect.TypeOf(struct{ F func([2]int) int }{}), reflect.TypeOf(struct{ F func([3]int) int }{})
	for _, f := range []any{two, three} {
		t := reflect.TypeOf(f)
		made := reflect.StructOf([]reflect.StructField{{Name: "F", Type: t}})
		v := reflect.New(made).Elem()
		v.Field(0).Set(reflect.ValueOf(f))
		x := v.Field(0).Interface()
		_, is2 := x.(func([2]int) int)
		_, is3 := x.(func([3]int) int)
		_, struct2 := v.Interface().(struct{ F func([2]int) int })
		fmt.Println(made, made == written2, made == written3, made.Field(0).Type == t, reflect.TypeOf(x) == t, reflect.TypeOf(f), is2, is3, struct2)
		fmt.Println(v.Field(0).Call([]reflect.Value{reflect.Zero(t.In(0))})[0])
	}
	x := any(three)
	fmt.Println(x.(func([3]int) int)([3]int{1}))
}

func in(f any, i int) reflect.Type  { return reflect.TypeOf(f).In(i) }
func out(f any, i int) reflect.Type { return reflect.TypeOf(f).Out(i) }

func main() {
	m := &Module{7}
	app := App{m}
	var w Watcher = m
	var h Hash
	var n Nest
	s := Fields{H: hash, Hs: []Hash{nil, hash}, Ws: map[string]Watch{"a": nil}, P: &h, C: make(chan Nest, 1)}
	v := reflect.ValueOf(&s).Elem()
	field := func(i int) reflect.Type { return v.Type().Field(i).Type }
	rm := reflect.ValueOf(m)

	places("Hash", reflect.TypeOf(hash), reflect.TypeOf(func([4]byte) (r [2]int) { return }), reflect.TypeOf(m.Hash), reflect.TypeOf(app.Hash),
		rm.MethodByName("Hash").Type(), reflect.TypeOf(h), reflect.TypeOf(Hash(nil)), reflect.TypeFor[Hash](),
		reflect.TypeOf((*Hash)(nil)).Elem(), reflect.TypeOf(&h).Elem(), reflect.TypeOf(new(Hash)).Elem(), field(0), v.Field(0).Type(),
		reflect.TypeOf(v.Field(0).Interface()), v.Field(0).Addr().Type().Elem(), in(m.Use, 0), out(m.Hasher, 0), out((*Module).Hasher, 0),
		rm.MethodByName("Hasher").Call(nil)[0].Type(), reflect.TypeOf(m.Hasher()), field(4).Elem(), v.Field(4).Index(0).Type(),
		reflect.TypeOf(s.Hs).Elem(), reflect.TypeOf([]Hash{}).Elem(), reflect.TypeOf([]Hash(nil)).Elem(), field(6).Elem(), v.Field(6).Elem().Type(),
		in(func(map[string][]Hash) {}, 0).Elem().Elem(), reflect.Zero(reflect.TypeOf(h)).Type(),
		reflect.New(reflect.TypeOf(h)).Elem().Type(), reflect.TypeOf(reflect.New(reflect.TypeOf(h)).Interface()).Elem(),
		reflect.FuncOf([]reflect.Type{reflect.TypeOf([4]byte{})}, []reflect.Type{reflect.TypeOf([2]int{})}, false))
	places("Watch", reflect.TypeOf(watch), reflect.TypeOf(func(<-chan int, [3]int) chan<- string { return nil }), reflect.TypeOf(m.Watch),
		reflect.TypeOf(app.Watch), reflect.TypeOf(w.Watch), rm.MethodByName("Watch").Type(), reflect.TypeOf(Watch(nil)), reflect.TypeFor[Watch](),
		reflect.TypeOf((*Watch)(nil)).Elem(), field(1), field(2), v.Field(2).Type(), in(m.Use, 1), field(5).Elem(), reflect.TypeOf(s.Ws).Elem(),
		v.Field(5).MapIndex(reflect.ValueOf("a")).Type(), reflect.TypeOf(v.Field(5).Interface()).Elem(), reflect.MakeSlice(reflect.SliceOf(field(1)), 1, 1).Index(0).Type(),
		reflect.MapOf(reflect.TypeOf(""), field(1)).Elem(), reflect.PointerTo(field(1)).Elem(), reflect.TypeOf([]*Watch{}).Elem().Elem())
	places("Nest", reflect.TypeOf(nest), reflect.TypeOf(func(func(chan<- int) [2]int) (r func(<-chan int), e error) { return }), reflect.TypeOf(m.Nest),
		reflect.TypeOf(n), reflect.TypeFor[Nest](), field(3), field(7).Elem(), reflect.TypeOf(s.C).Elem(), reflect.ChanOf(reflect.BothDir, field(3)).Elem())
	places("func(chan<- int) [2]int", in(nest, 0), in(m.Nest, 0), reflect.TypeOf(func(chan<- int) (r [2]int) { return }), field(7).Elem().In(0))
	places("func(<-chan int)", out(nest, 0), out(m.Nest, 0), reflect.TypeOf(func(<-chan int) {}), reflect.TypeOf(n).Out(0))

	fmt.Println(reflect.TypeOf(s.Hs), reflect.TypeOf(s.Ws), reflect.TypeOf(&h), reflect.TypeOf(s.C))
	fmt.Println(reflect.TypeOf(hash) == reflect.TypeOf(func([4]byte) (r [3]int) { return }), reflect.TypeOf(func(chan int) {}) == out(nest, 0))
	fmt.Println(reflect.TypeOf((*App).Watch), reflect.TypeOf(Watcher.Watch), reflect.TypeOf(m).Method(2).Type)

	// a registry of constructors, resolved by the types of a func's parameters
	made := map[reflect.Type]reflect.Value{}
	for _, f := range []any{m.Hasher, func() Watch { return m.Watch }, func() []Watch { return []Watch{watch} }, func() <-chan int { return make(chan int, 3) }} {
		for _, r := range reflect.ValueOf(f).Call(nil) {
			made[r.Type()] = r
		}
	}
	call := func(f any) {
		var args []reflect.Value
		for i := range reflect.TypeOf(f).NumIn() {
			a, ok := made[in(f, i)]
			if !ok {
				fmt.Println("no", in(f, i))
				return
			}
			args = append(args, a)
		}
		for _, r := range reflect.ValueOf(f).Call(args) {
			fmt.Println(r)
		}
	}
	call(m.Use)
	call(func(h Hash, c <-chan int, ws []Watch) string {
		return fmt.Sprint(h([4]byte{3: 5}), cap(ws[0](c, [3]int{2: 4})))
	})
	call(func(func([5]byte) [2]int) {})
	call(func(func(chan int, [3]int) chan<- string) {})

	// assertions and type switches tell the types apart
	for _, x := range []any{h, m.Hash, Watch(nil), func(chan<- int) {}, (func(<-chan int))(nil)} {
		switch f := x.(type) {
		case func([5]byte) [2]int:
			fmt.Println("wrong length", f == nil)
		case Hash:
			fmt.Println("Hash", f == nil)
		case func(<-chan int):
			fmt.Println("receive", f == nil)
		case func(chan<- int):
			fmt.Println("send", f == nil)
		case Watch:
			fmt.Println("Watch", f == nil)
		}
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		_ = any(m.Watch).(func(chan<- int, [3]int) chan<- string)
	}()

	structs()

	places("[]Hash", reflect.TypeOf([]Hash{}), in(chain, 0), in(m.Chain, 0), in((*Module).Chain, 1), rm.MethodByName("Chain").Type().In(0))
	places("others", in(chain, 1).Elem(), reflect.TypeOf(watch), in(m.Chain, 1).Elem().Elem(), out(m.Chain, 0).Elem())
	fmt.Println(reflect.TypeOf(chain), out(chain, 0).Elem().Elem() == reflect.TypeOf(nest), in(chain, 2).Elem() == reflect.TypeOf(hash))

	set := func(target, value any) { reflect.ValueOf(target).Elem().Set(reflect.ValueOf(value)) }
	set(&h, m.Hash)
	set(&s.V, w.Watch)
	fmt.Println(h([4]byte{3: 1}), cap(s.V(nil, [3]int{})), reflect.TypeOf(Pair[Hash]{}).Field(1).Type.NumOut())
	fmt.Printf("%T %T %T\n", s.V, s.Ws, Pair[int]{})
}

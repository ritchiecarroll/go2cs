// The pointer number of a reflect.Type: one type, one number, always the same.
package main

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
	"unsafe"
)

type User struct{ n int }
type UserID int
type UserIDs []UserID
type UserIDx int
type Userx struct{ n int }
type User1 struct{ n int }
type User2 struct{ n int }
type Username string
type UserNameMap map[string]User
type G[T any] struct{ v T }
type Pair[A, B any] struct {
	a A
	b B
}
type Iface interface{ M() }
type Iface2 interface{ M() }
type Fn func(int) string
type Fn2 func(int) string

func num(t reflect.Type) uintptr { return reflect.ValueOf(t).Pointer() }

func named() []reflect.Type {
	return []reflect.Type{
		reflect.TypeFor[User](), reflect.TypeFor[UserID](), reflect.TypeFor[UserIDs](), reflect.TypeFor[UserIDx](), reflect.TypeFor[Userx](),
		reflect.TypeFor[User1](), reflect.TypeFor[User2](), reflect.TypeFor[Username](), reflect.TypeFor[UserNameMap](),
		reflect.TypeFor[*User](), reflect.TypeFor[*UserID](), reflect.TypeFor[**User](), reflect.TypeFor[[]User](), reflect.TypeFor[[]UserID](),
		reflect.TypeFor[[]*User](), reflect.TypeFor[map[string]any](), reflect.TypeFor[map[string]uint8](), reflect.TypeFor[map[string]uint16](),
		reflect.TypeFor[map[string]User](), reflect.TypeFor[map[string]UserID](), reflect.TypeFor[map[User]string](), reflect.TypeFor[map[UserID]string](),
		reflect.TypeFor[chan User](), reflect.TypeFor[<-chan User](), reflect.TypeFor[chan<- User](), reflect.TypeFor[chan UserID](),
		reflect.TypeFor[func(User) UserID](), reflect.TypeFor[func(UserID) User](), reflect.TypeFor[func(User)](), reflect.TypeFor[func(...User)](), reflect.TypeFor[func([]User)](),
		reflect.TypeFor[G[int]](), reflect.TypeFor[G[int8]](), reflect.TypeFor[G[string]](), reflect.TypeFor[G[User]](), reflect.TypeFor[G[UserID]](), reflect.TypeFor[G[G[int]]](),
		reflect.TypeFor[Pair[int, string]](), reflect.TypeFor[Pair[string, int]](), reflect.TypeFor[*G[int]](), reflect.TypeFor[[]G[int]](),
		reflect.TypeFor[Iface](), reflect.TypeFor[Iface2](), reflect.TypeFor[any](), reflect.TypeFor[error](), reflect.TypeFor[Fn](), reflect.TypeFor[Fn2](),
		reflect.TypeFor[struct{ n int }](), reflect.TypeFor[struct{ m int }](), reflect.TypeFor[struct{ n int8 }](), reflect.TypeFor[struct {
			n int `json:"n"`
		}](),
		reflect.TypeFor[[1]int](), reflect.TypeFor[[10]int](), reflect.TypeFor[[100]int](), reflect.TypeFor[[1]int8](), reflect.TypeFor[[2][3]int](), reflect.TypeFor[[3][2]int](),
		reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[uint](), reflect.TypeFor[uint8](),
		reflect.TypeFor[uintptr](), reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](), reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[bool](),
		reflect.TypeFor[unsafe.Pointer](), reflect.TypeFor[reflect.Type](), reflect.TypeFor[reflect.Value](), reflect.TypeFor[reflect.Kind](), reflect.TypeFor[sync.Mutex](), reflect.TypeFor[*sync.Mutex](),
	}
}

func made() []reflect.Type {
	ts := []reflect.Type{}
	user := reflect.TypeFor[User]()
	for n := 0; n < 120; n++ {
		ts = append(ts, reflect.ArrayOf(n+200, user))
		ts = append(ts, reflect.ArrayOf(n+200, reflect.TypeFor[UserID]()))
	}
	t := user
	for n := 0; n < 20; n++ {
		t = reflect.PointerTo(t)
		ts = append(ts, t)
	}
	t = user
	for n := 0; n < 20; n++ {
		t = reflect.SliceOf(t)
		ts = append(ts, t)
	}
	for _, k := range []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[int](), reflect.TypeFor[UserID](), user} {
		for _, e := range []reflect.Type{reflect.TypeFor[int16](), reflect.TypeFor[int64](), user, reflect.TypeFor[Userx](), reflect.TypeFor[*User]()} {
			ts = append(ts, reflect.MapOf(k, e), reflect.ChanOf(reflect.BothDir, reflect.MapOf(k, e)), reflect.FuncOf([]reflect.Type{k}, []reflect.Type{e}, false))
		}
	}
	return ts
}

func distinct(ts []reflect.Type) (int, int, int) {
	byNum := map[uintptr]reflect.Type{}
	byType := map[reflect.Type]bool{}
	clash := 0
	for _, t := range ts {
		n := num(t)
		if other, ok := byNum[n]; ok && other != t {
			clash++
		}
		byNum[n] = t
		byType[t] = true
	}
	return len(byType), len(byNum), clash
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	types, nums, clash := distinct(named())
	return fmt.Sprint(len(named()), types, nums, clash)
}

func u0002() string {
	types, nums, clash := distinct(made())
	all := append(named(), made()...)
	t2, n2, c2 := distinct(all)
	return fmt.Sprint(len(made()), types, nums, clash, t2, n2, c2)
}

func u0003() string {
	u := User{}
	a := num(reflect.TypeOf(u))
	b := num(reflect.TypeOf(&u).Elem())
	c := num(reflect.TypeFor[User]())
	d := num(reflect.TypeOf([]User{}).Elem())
	e := num(reflect.ValueOf(u).Type())
	f := num(reflect.TypeOf(map[string]User{}).Elem())
	g := num(reflect.PointerTo(reflect.TypeFor[User]()).Elem())
	h := num(reflect.TypeOf(struct{ u User }{}).Field(0).Type)
	return fmt.Sprint(a == b, a == c, a == d, a == e, a == f, a == g, a == h, a != 0, a != num(reflect.TypeFor[UserID]()), a != num(reflect.TypeFor[*User]()))
}

func u0004() string {
	ok := true
	for _, t := range append(named(), made()...) {
		v := reflect.ValueOf(t)
		n := v.Pointer()
		if n == 0 || uintptr(v.UnsafePointer()) != n || fmt.Sprintf("%p", t) != fmt.Sprintf("0x%x", n) || num(t) != n {
			ok = false
		}
	}
	return fmt.Sprint(ok, fmt.Sprintf("%v %s", reflect.TypeFor[User](), reflect.TypeFor[map[string]UserID]()), fmt.Sprint(reflect.TypeFor[G[UserID]](), reflect.TypeFor[[]*User]()))
}

func u0005() string {
	cache := map[uintptr]string{}
	all := append(named(), made()...)
	for _, t := range all {
		cache[num(t)] = t.String()
	}
	wrong := 0
	for _, t := range all {
		if cache[num(t)] != t.String() {
			wrong++
		}
	}
	return fmt.Sprint(len(all), wrong, cache[num(reflect.TypeFor[User]())], cache[num(reflect.TypeFor[UserID]())], cache[num(reflect.TypeFor[map[string]uint8]())], cache[num(reflect.TypeFor[map[string]any]())])
}

func u0006() string {
	var wg sync.WaitGroup
	results := make([][]uintptr, 8)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for n := 0; n < 150; n++ {
				results[g] = append(results[g], num(reflect.ArrayOf(n+1000, reflect.TypeFor[Userx]())))
			}
		}(g)
	}
	wg.Wait()
	same := true
	seen := map[uintptr]bool{}
	for n := 0; n < 150; n++ {
		for g := 1; g < 8; g++ {
			if results[g][n] != results[0][n] {
				same = false
			}
		}
		seen[results[0][n]] = true
	}
	return fmt.Sprint(same, len(seen))
}

func u0007() string {
	type key struct{ t uintptr }
	m := map[key][]string{}
	for _, v := range []any{User{}, UserID(1), UserIDx(2), Userx{}, User1{}, User2{}, Username("a"), UserIDs{}, UserNameMap{}, &User{}, G[int]{}, G[int8]{}} {
		k := key{num(reflect.TypeOf(v))}
		m[k] = append(m[k], reflect.TypeOf(v).String())
	}
	sizes := []int{}
	for _, names := range m {
		sizes = append(sizes, len(names))
	}
	sort.Ints(sizes)
	return fmt.Sprint(len(m), sizes)
}

func u0008() string {
	var i any = User{}
	var e any = &User{}
	return fmt.Sprint(fmt.Sprintf("%v|%s|%T", reflect.TypeOf(i), reflect.TypeOf(e), reflect.TypeOf(i)), reflect.TypeOf(i) == reflect.TypeFor[User](), reflect.TypeOf(i).Kind(), reflect.ValueOf(reflect.TypeOf(i)).Kind())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
}

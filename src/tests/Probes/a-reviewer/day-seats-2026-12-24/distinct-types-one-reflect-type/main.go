// Which distinct types are one reflect.Type.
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

func main() {
	all := append(named(), made()...)
	pairs := 0
	for i := range all {
		for j := i + 1; j < len(all); j++ {
			if all[i] == all[j] {
				pairs++
				fmt.Printf("ONE TYPE: %d %v AND %d %v numbers equal %v\n", i, all[i], j, all[j], num(all[i]) == num(all[j]))
			}
		}
	}
	fmt.Println("pairs", pairs, len(all))
	_ = sort.Ints
	_ = sync.Mutex{}
	_ = distinct
}

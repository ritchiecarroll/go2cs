package main

// The same with no tilde, `[4]byte`, across packages, in nested, unnamed and local structs, and through reflect and JSON; and a
// constraint that is a struct with an array in it.

import (
	"encoding/json"
	"fmt"
	"reflect"

	"go2cs/TypeParamArrayConstraint/keylib"
)

type holder interface{ struct{ A [2]int } }

type namedRec struct{ A [2]int }

type mixedHolder interface{ namedRec }

type plain interface{ struct{ X, Y int } }

func zeroHolder[T holder]() T { var t T; return t }

func zeroNamed[T mixedHolder]() (T, []T, map[int]T) { var t T; return t, make([]T, 1), map[int]T{} }

func zeroPlain[T plain]() T { var t T; return t }

type words[T interface{ [3]string }] struct {
	class, in T
	params    T
	next      *words[T]
}

func (w *words[T]) at(i int) *string { return &w.class[i] }

type out struct {
	w words[[3]string]
	k [2]words[[3]string]
}

func localExact[T interface{ [3]int }](t T) string {
	type state struct {
		cur, old T
		inner    struct{ v T }
	}
	var s state
	s.cur[1] = 4
	u := state{cur: t}
	p := new(state)
	l := make([]state, 1)
	var a [2]state
	m := map[string]state{}
	return fmt.Sprint(s, u, *p, l, a, m["x"], len(p.inner.v))
}

type pair[A interface{ [2]int }, B any] struct {
	a A
	b B
}

func two[A interface{ [2]int }, B any]() pair[A, B] { return pair[A, B]{} }

func swap[T interface{ [2]int }](p, q *T) { *p, *q = *q, *p; (*p)[0]++ }

func deref[T interface{ [2]int }]() T { p := new(T); (*p)[1] = 3; q := *p; q[0] = 9; return *p }

func exactArms() {
	s := keylib.New[[4]byte]()
	fmt.Println(s.Add([4]byte{1, 2, 3, 4}), s.Add([4]byte{5}))
	fmt.Println(s.Last())
	fmt.Println(s.Find(func(k [4]byte) bool { return k[0] == 5 }))
	fmt.Println(s.Find(func(k [4]byte) bool { return false }))
	fmt.Println(keylib.Zero[[4]byte](), keylib.ZeroOf[[2]byte](), keylib.ZeroOf[keylib.Two]())
	fmt.Println(keylib.Mixed([2]byte{0, 5}), keylib.Mixed(keylib.Two{1}))
	e := keylib.Entry[[4]byte, string]{Val: "v"}
	fmt.Println(e, e.Seen(), e.Key)
	e.Key[3] = 8
	f := e
	f.Key[3] = 9
	fmt.Println(e, f, e == f, keylib.Entry[[4]byte, int]{} == *new(keylib.Entry[[4]byte, int]))
	var em keylib.Embeds[[4]byte]
	em.Key[0] = 1
	em.More[1].Key[2] = 7
	fmt.Println(em.Key, em.More, em.Seen(), keylib.Embeds[[4]byte]{}.Key)
	fmt.Println(zeroHolder[struct{ A [2]int }](), zeroPlain[struct{ X, Y int }]())
	fmt.Println(zeroNamed[namedRec]())
	o := out{}
	*o.w.at(1) = "one"
	o.k[1].in[2] = "two"
	fmt.Printf("%q %q %q\n", o.w.class, o.k[0].params, o.k[1].in)
	fmt.Println(localExact([3]int{7, 8, 9}))
	fmt.Println(two[[2]int, string](), pair[[2]int, int]{b: 1})
	x, y := [2]int{1, 2}, [2]int{3, 4}
	swap(&x, &y)
	fmt.Println(x, y, deref[[2]int]())
	js, err := json.Marshal(e)
	fmt.Println(string(js), err)
	var d keylib.Entry[[4]byte, string]
	fmt.Println(json.Unmarshal([]byte(`{"Val":"w","Key":[9,8,7]}`), &d), d)
	t := reflect.TypeOf(d)
	fmt.Println(t.Field(1).Type, t.Field(1).Type.Len(), reflect.New(t).Elem().Field(1).Len(), reflect.Zero(t).Interface())
	fmt.Println(reflect.DeepEqual(d, keylib.Entry[[4]byte, string]{}), reflect.TypeOf(s).Elem().Field(1).Type)
}

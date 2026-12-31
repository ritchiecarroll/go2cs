package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
	"sync/atomic"
)

type Named interface{ Name() string }

type Dog struct{ N string }

func (d Dog) Name() string { return d.N }

type kennel struct {
	dogs  map[struct{ Dog }]struct{ *Dog }
	boxes []Box[struct {
		Dog
		Age int `json:"age"`
	}]
	pool atomic.Pointer[struct{ Hits int }]
	errs map[struct{ Code int }]struct{ error }
}

type tree struct {
	kids map[struct{ L, R int }]Box[*struct {
		Inner map[struct{ D int }]struct{ E [2]struct{ F int } }
	}]
}

var table = map[string]Box[struct{ X, Y int }]{"a": {struct{ X, Y int }{1, 2}}}

var lookup = func(m map[struct{ A int }]struct{ B int }) struct{ B int } { return m[struct{ A int }{1}] }

func keys[M ~map[K]V, K comparable, V any](m M) (r []K) {
	for k := range m {
		r = append(r, k)
	}
	return
}

func (k *kennel) add(d Dog) *kennel {
	k.dogs[struct{ Dog }{d}] = struct{ *Dog }{&d}
	return k
}

func generic[T any](v T) map[struct{ G string }]T {
	return map[struct{ G string }]T{{"g"}: v}
}

func members() {
	k := (&kennel{dogs: map[struct{ Dog }]struct{ *Dog }{}}).add(Dog{"rex"})
	for a, b := range k.dogs {
		var n Named = a
		fmt.Println(n.Name(), b.Name(), Named(b).Name())
	}
	k.boxes = append(k.boxes, Box[struct {
		Dog
		Age int `json:"age"`
	}]{})
	k.boxes[0].V.Age = 3
	k.boxes[0].V.N = "bo"
	js, err := json.Marshal(k.boxes)
	fmt.Println(string(js), err, k.boxes[0].V.Name())
	k.pool.Store(&struct{ Hits int }{8})
	k.pool.Load().Hits++
	fmt.Println(k.pool.Load().Hits)
	k.errs = map[struct{ Code int }]struct{ error }{{1}: {errors.New("bad")}}
	fmt.Println(k.errs[struct{ Code int }{1}])
	var e error = k.errs[struct{ Code int }{1}]
	fmt.Println(e.Error())
	fmt.Println(reflect.TypeOf(*k).Field(1).Type, reflect.TypeOf(tree{}).Field(0).Type)
	fmt.Println(table["a"].V.Y, lookup(map[struct{ A int }]struct{ B int }{{1}: {5}}))
	ks := keys(map[struct{ A int }]struct{ B int }{{2}: {}, {1}: {}})
	sort.Slice(ks, func(i, j int) bool { return ks[i].A < ks[j].A })
	fmt.Println(ks)
	fmt.Println(generic(4)[struct{ G string }{"g"}])
	var m sync.Map
	m.Store(struct{ A int }{1}, struct{ B int }{2})
	v, ok := m.Load(struct{ A int }{1})
	fmt.Println(v.(struct{ B int }).B, ok)
	t := tree{kids: map[struct{ L, R int }]Box[*struct {
		Inner map[struct{ D int }]struct{ E [2]struct{ F int } }
	}]{{1, 2}: {}}}
	fmt.Println(len(t.kids), t.kids[struct{ L, R int }{1, 2}].V == nil)
	func() {
		type pair = struct {
			a map[struct{ P int }]struct{ Q int }
		}
		p := pair{a: map[struct{ P int }]struct{ Q int }{{1}: {2}}}
		p.a[struct{ P int }{3}] = struct{ Q int }{4}
		fmt.Println(p)
	}()
	c := make(chan map[struct{ A int }]struct{ B int }, 1)
	c <- map[struct{ A int }]struct{ B int }{{9}: {9}}
	for k, v := range <-c {
		k.A, v.B = v.B, k.A+1
		fmt.Println(k, v)
	}
	any1 := any(Box[struct{ X, Y int }]{})
	_, same := any1.(Box[struct{ X, Y int }])
	_, other := any1.(Box[struct{ X, Z int }])
	fmt.Println(same, other)
}

type S struct{ *Dog }

func conversions() {
	d := &Dog{"a"}
	fmt.Println(Named(S{d}).Name())
	x := struct{ *Dog }{d}
	fmt.Println(Named(x).Name())
	y := struct{ Dog }{*d}
	fmt.Println(Named(y).Name())
	var n Named = struct{ *Dog }{d}
	fmt.Println(n.Name())
}

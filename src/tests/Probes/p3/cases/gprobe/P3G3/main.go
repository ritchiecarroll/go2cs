// Review probe: another package's generic structs, which embed sync and time types, embedded here under other
// type parameter names and orders.
package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go2cs/P3G3/lib"
)

type mine[A lib.Number, B comparable] struct {
	lib.Guarded[B, A]
	name string
}

type deep[X comparable] struct{ mine[float64, X] }

type viaPtr[N lib.Number] struct{ *lib.Guarded[string, N] }

type stampedBox[E any] struct{ lib.Stamp[E] }

type plainTop struct{ lib.Plain }

type twiceTop[Q any] struct {
	lib.Twice[Q]
	q Q
}

func isLocker(v any) bool { _, ok := v.(sync.Locker); return ok }

func held(l interface {
	TryLock() bool
	Unlock()
}) bool {
	if l.TryLock() {
		l.Unlock()
		return false
	}
	return true
}

type adder[K comparable, V lib.Number] interface {
	Add(K, V) V
	Len() int
}

func main() {
	var g lib.Guarded[string, int]
	fmt.Println("01", isLocker(&g), isLocker(g), g.Add("a", 2), g.Add("a", 3), g.Len())
	sync.Locker(&g).Lock()
	fmt.Println("02", held(&g))
	g.Unlock()

	var m mine[int64, string]
	fmt.Println("03", isLocker(&m), isLocker(m), m.Add("a", 2), m.Add("a", 3), m.Len())
	var l sync.Locker = &m
	l.Lock()
	fmt.Println("04", held(&m), held(&m.Guarded), held(&m.Guarded.Mutex))
	l.Unlock()
	var ad adder[string, int64] = &m
	fmt.Println("05", ad.Add("b", 1), ad.Len())

	var d deep[int]
	fmt.Println("06", isLocker(&d), d.Add(1, 1.5), d.Add(1, 1.5), d.Len())
	sync.Locker(&d).Lock()
	fmt.Println("07", held(&d.mine.Guarded.Mutex))
	d.Unlock()

	vp := viaPtr[float64]{&lib.Guarded[string, float64]{}}
	fmt.Println("08", isLocker(vp), isLocker(&vp), vp.Add("x", 0.5), vp.Len())
	sync.Locker(vp).Lock()
	fmt.Println("09", held(vp.Guarded))
	vp.Unlock()

	at := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	sb := stampedBox[int]{lib.Stamp[int]{Time: at, Tag: 9}}
	fmt.Println("10", sb, sb.Label(), sb.Year())
	j, err := json.Marshal(sb)
	fmt.Println("11", string(j), err)
	_, lb := any(sb).(interface{ Label() string })
	_, st := any(sb).(fmt.Stringer)
	_, ju := any(&sb).(json.Unmarshaler)
	fmt.Println("12", lb, st, ju)
	err = json.Unmarshal([]byte(`"2031-02-03T04:05:06Z"`), &sb)
	fmt.Println("13", err, sb.Year(), sb.Tag)

	var pt plainTop
	fmt.Println("14", isLocker(&pt), isLocker(pt), pt.Add("k", 4), pt.Len())
	sync.Locker(&pt).Lock()
	fmt.Println("15", held(&pt.Plain.Guarded.Mutex))
	pt.Unlock()

	tt := twiceTop[string]{lib.Twice[string]{Stamp: lib.Stamp[string]{Time: at, Tag: "t"}}, "q"}
	fmt.Println("16", tt, tt.Label(), tt.Month())
	j, err = json.Marshal(tt)
	fmt.Println("17", string(j), err)
	var s fmt.Stringer = tt
	fmt.Println("18", s.String())
	var tw lib.Twice[int]
	tw.Time = at
	fmt.Println("19", tw, tw.Label())
}

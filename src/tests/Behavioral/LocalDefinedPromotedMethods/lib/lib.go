package lib

import (
	"bytes"
	"fmt"
	"io"
	"sync"
)

// Set and Len have the names of promoted methods.
var Set = 3

func Len() int { return Set }

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }
func (i inner) Len() int   { return i.v }

type Base struct {
	inner
	sync.Mutex
	*bytes.Buffer
}

type sizer interface{ Len() int }

func Run() string {
	type local Base
	l := local{Buffer: &bytes.Buffer{}}
	set := l.inner.Set
	set(2)
	write := l.WriteString
	write("ab")
	l.Write([]byte("cd"))
	lock := l.Lock
	lock()
	var w io.Writer = &l
	fmt.Fprint(w, "ef")
	e := (*local).WriteByte
	e(&l, 'g')
	return fmt.Sprint(l.Buffer.String(), " ", l.TryLock(), " ", l.v, " ", Len())
}

func Generic[K comparable, V any](k K, v V) string {
	type pair struct {
		inner
		k K
		v V
	}
	type local pair
	l := local{k: k, v: v}
	f := l.Set
	f(5)
	g := l.Len
	var s sizer = l
	return fmt.Sprint(l.k, l.v, g(), s.Len())
}

func Literal() func() int {
	return func() int {
		type base struct{ inner }
		type local base
		var l local
		f := (*local).Set
		f(&l, 6)
		return sizer(l).Len()
	}
}

var Value = func() int {
	type base struct{ inner }
	type local base
	l := &local{}
	f := l.Set
	f(7)
	return l.Len()
}()

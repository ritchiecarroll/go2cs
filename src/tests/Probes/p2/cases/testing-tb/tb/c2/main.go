package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sync"
	"time"
)

type rt struct{ reflect.Type }

func (rt) Name() string { return "own" }

type lk struct{ sync.Locker }
type er struct {
	error
	n int
}
type st struct{ fmt.State }
type rd struct{ io.Reader }
type cx struct{ context.Context }
type va struct{ reflect.Value }
type tm struct{ time.Time }
type mu struct{ sync.Mutex }
type pm struct{ *sync.Mutex }

type fm struct{}

func (fm) Format(s fmt.State, r rune) {
	w, ok := s.Width()
	x := st{s}
	fmt.Fprint(x, "fm ", w, ok, string(r))
	var y fmt.State = &x
	fmt.Fprint(y, "|", y.Flag('+'))
}

func main() {
	t := rt{reflect.TypeOf(3)}
	var i reflect.Type = t
	var p reflect.Type = &t
	fmt.Println(i.Name(), p.Kind(), i.Size(), p.String(), i.Comparable())
	_, ok := any(t).(reflect.Type)
	_, ok2 := any(&t).(reflect.Type)
	fmt.Println(ok, ok2)
	var m sync.Mutex
	l := lk{&m}
	l.Lock()
	fmt.Println(m.TryLock())
	l.Unlock()
	var sl sync.Locker = &l
	sl.Lock()
	sl.Unlock()
	e := er{errors.New("e"), 1}
	var ee error = e
	var ep error = &e
	fmt.Println(ee, ep, errors.Is(ee, e.error))
	fmt.Printf("%+5v\n", fm{})
	c := cx{context.Background()}
	var cc context.Context = &c
	fmt.Println(cc.Err(), c.Value(1))
	v := va{reflect.ValueOf(4)}
	fmt.Println(v.Int(), tm{}.IsZero())
	var a, b sync.Locker = &mu{}, pm{&m}
	a.Lock()
	b.Lock()
	b.Unlock()
}

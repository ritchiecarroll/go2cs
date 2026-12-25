package lib

import "fmt"

type System struct {
	Name string
	n    int
}

func (s *System) Tick() int     { s.n++; return s.n }
func (s System) String() string { return "sys:" + s.Name }
func (s System) Do(f func(int) int, more ...int) int {
	t := f(s.n)
	for _, m := range more {
		t += m
	}
	return t
}

type Microsoft[T any] struct{ V T }

func (m Microsoft[T]) Get() T { return m.V }

type Namer interface{ Name() string }
type Impl int

func (i Impl) Name() string { return fmt.Sprint("impl", int(i)) }

func Try(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered %v", r)
		}
	}()
	f()
	return nil
}

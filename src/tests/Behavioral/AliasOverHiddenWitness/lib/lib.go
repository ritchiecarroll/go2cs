// Package lib declares generic flags the way github.com/urfave/cli/v3 does: every exported flag type is an alias of one
// generic type whose last type argument is a type of this package that only the alias names.
package lib

import (
	"fmt"
	"strconv"
	"strings"
)

type Value interface {
	String() string
	Set(string) error
}

type ValueCreator[T any, C any] interface {
	Create(T, *T, C) Value
	ToString(T) string
}

type Flag interface {
	Names() []string
	Set(string) error
	Show() string
}

type StringConfig struct{ TrimSpace bool }

type IntegerConfig struct{ Base int }

// FlagBase holds its last type parameter by value and calls that parameter's methods.
type FlagBase[T any, C any, VC ValueCreator[T, C]] struct {
	Name    string
	Value   T
	Config  C
	creator VC
	value   Value
	target  *T
}

func (f *FlagBase[T, C, VC]) Names() []string { return []string{f.Name} }

func (f *FlagBase[T, C, VC]) Set(s string) error {
	if f.value == nil {
		f.target = new(T)
		f.value = f.creator.Create(f.Value, f.target, f.Config)
	}
	return f.value.Set(s)
}

func (f *FlagBase[T, C, VC]) Get() T {
	if f.target == nil {
		return f.Value
	}
	return *f.target
}

func (f *FlagBase[T, C, VC]) Show() string { return f.Name + "=" + f.creator.ToString(f.Get()) }

type (
	StringFlag      = FlagBase[string, StringConfig, stringValue]
	IntFlag         = FlagBase[int, IntegerConfig, intValue[int]]
	Int8Flag        = FlagBase[int8, IntegerConfig, intValue[int8]]
	StringSlice     = SliceBase[string, StringConfig, stringValue]
	StringSliceFlag = FlagBase[[]string, StringConfig, StringSlice]
)

type stringValue struct {
	destination *string
	trimSpace   bool
}

func (s stringValue) Create(val string, p *string, c StringConfig) Value {
	*p = val
	return &stringValue{destination: p, trimSpace: c.TrimSpace}
}

func (s stringValue) ToString(val string) string { return strconv.Quote(val) }

func (s *stringValue) Set(val string) error {
	if s.trimSpace {
		val = strings.TrimSpace(val)
	}
	*s.destination = val
	return nil
}

func (s *stringValue) String() string { return *s.destination }

type intValue[T int | int8] struct {
	val  *T
	base int
}

func (i intValue[T]) Create(val T, p *T, c IntegerConfig) Value {
	*p = val
	return &intValue[T]{val: p, base: c.Base}
}

func (i intValue[T]) ToString(val T) string { return strconv.FormatInt(int64(val), 10) }

func (i *intValue[T]) Set(s string) error {
	v, err := strconv.ParseInt(s, i.base, 64)
	if err != nil {
		return err
	}
	if int64(T(v)) != v {
		return fmt.Errorf("%s does not fit", s)
	}
	*i.val = T(v)
	return nil
}

func (i *intValue[T]) String() string { return strconv.FormatInt(int64(*i.val), 10) }

// SliceBase is itself a type argument of FlagBase, and takes the hidden creator of its elements.
type SliceBase[T any, C any, VC ValueCreator[T, C]] struct {
	slice *[]T
	value Value
	elem  *T
	set   bool
}

func (s SliceBase[T, C, VC]) Create(val []T, p *[]T, c C) Value {
	*p = append([]T{}, val...)
	elem := new(T)
	var creator VC
	var zero T
	return &SliceBase[T, C, VC]{slice: p, elem: elem, value: creator.Create(zero, elem, c)}
}

func (s SliceBase[T, C, VC]) ToString(val []T) string {
	var creator VC
	var parts []string
	for _, v := range val {
		parts = append(parts, creator.ToString(v))
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func (s *SliceBase[T, C, VC]) Set(val string) error {
	if !s.set {
		*s.slice = nil
		s.set = true
	}
	if err := s.value.Set(val); err != nil {
		return err
	}
	*s.slice = append(*s.slice, *s.elem)
	return nil
}

func (s *SliceBase[T, C, VC]) String() string { return fmt.Sprint(*s.slice) }

type gauge struct{ n int }

func (g *gauge) Set(s string) { g.n, _ = strconv.Atoi(s) }

func (g gauge) Show() string { return "gauge " + strconv.Itoa(g.n) }

// Gauge is an alias of the hidden type itself.
type Gauge = gauge

func NewGauge(n int) *gauge { return &gauge{n} }

type level int

func (l level) Show() string { return "level " + strconv.Itoa(int(l)) }

type Levels = map[string]level

func DefaultLevels() Levels { return Levels{"a": 3} }

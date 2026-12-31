// Package lib has exported functions and methods that recover, and functions that defer what another package hands them.
package lib

import "fmt"

// Read is what the last recover returned.
var Read any

func Catch()                     { Read = recover() }
func CatchAs(name string)        { Read = with(name, recover()) }
func CatchAll(names ...string)   { Read = with(fmt.Sprint(len(names)), recover()) }
func CatchRet() error            { Read = recover(); return nil }
func CatchOf[T any](v T) T       { Read = with(fmt.Sprint(v), recover()); return v }
func CatchLater()                { defer recover() }
func CatchTwice()                { first := recover(); Read = fmt.Sprint(first, " ", recover()) }
func Around()                    { Catch() }
func AroundAs(name string) error { CatchAs(name); return nil }
func AroundLit()                 { func() { Catch() }() }
func Handler() func()            { return Catch }
func Run(f func())               { f() }

func with(name string, r any) any {
	if r == nil {
		return nil
	}
	return fmt.Sprint(name, ":", r)
}

// CatchErr stores the panic, as many a package's own `defer handle(&err)` does.
func CatchErr(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("caught %v", r)
		Read = *err
	}
}

type Guard struct{ Name string }

func (g Guard) Close()              { Read = with(g.Name, recover()) }
func (g *Guard) ClosePtr()          { Read = with(g.Name, recover()) }
func (g Guard) CloseAs(n int) error { Read = with(fmt.Sprint(g.Name, n), recover()); return nil }

type Closer interface{ Close() }

// Reset is a type with the name of a method, which C# keeps apart.
type Reset struct{}

type Resetter interface{ Reset() }

func (g *Guard) Reset() { Read = with(g.Name, recover()) }

type Box[T any] struct{ V T }

func (b *Box[T]) Put(v T) error { b.V, Read = v, with(fmt.Sprint(v), recover()); return nil }

// Hook calls a func, and does not recover.
type Hook func()

func (h Hook) Fire()              { h() }
func (h *Hook) FirePtr()          { (*h)() }
func (h Hook) With(s string) bool { h(); return s != "" }

type Firer interface{ Fire() }

type Doer interface{ Do() }

type Hooks struct{ Done func() }

func (h Hooks) Run() { defer h.Done(); panic(1) }

// The functions that defer what they are handed.
func Defer(f func())                      { defer f(); panic(1) }
func DeferArg(f func(string), arg string) { defer f(arg); panic(1) }
func DeferRet(f func() error)             { defer f(); panic(1) }
func DeferAll(f func(...int))             { defer f(1, 2); panic(1) }
func DeferOf[T any](f func(T), v T)       { defer f(v); panic(1) }
func DeferDo(d Doer)                      { defer d.Do(); panic(1) }
func DeferDoValue(d Doer)                 { f := d.Do; defer f(); panic(1) }
func DeferLit(f func())                   { defer func() { f() }(); panic(1) }
func DeferHelp(d Doer)                    { defer help(d); panic(1) }
func help(d Doer)                         { d.Do() }

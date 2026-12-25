package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Handler func(string) string

func (h Handler) Invoke(s string) string   { return "[" + h(s) + "]" }
func (h Handler) Equals(o Handler) bool    { return false }
func (h Handler) GetHashCode() int         { return 42 }
func (h Handler) ToString() string         { return "hs" }
func (h Handler) GetType() string          { return "gt" }

type Invoker interface{ Invoke(string) string }

type Hook func()

func (h Hook) Invoke() { fmt.Print("before "); h(); fmt.Println("after") }

type Err func() error

func (e Err) Invoke() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return e()
}

type Names []string

func (n Names) Length() int      { return 100 + len(n) }
func (n Names) Count() int       { return 200 + len(n) }
func (n Names) Append(s string) Names { return append(n, "+"+s) }
func (n Names) Slice(a, b int) string { return fmt.Sprint("sl", a, b) }
func (n Names) ToArray() string  { return "ta" }
func (n Names) Clone() Names     { return Names{"cl"} }
func (n Names) IndexOf(s string) int { return -5 }
func (n Names) Contains(s string) bool { return s == "zz" }
func (n Names) ToString() string { return "ts" }
func (n Names) Equals(o Names) bool { return false }
func (n Names) CopyTo(o Names) int { return 77 }
func (n Names) Low() int { return 1 }
func (n Names) High() int { return 2 }
func (n Names) Capacity() int { return 3 }
func (n Names) IsEmpty() bool { return true }
func (n Names) Array() int { return 9 }
func (n Names) Source() int { return 8 }

type Reg map[string]int

func (r Reg) Add(k string, v int)       { r[k] = v * 10 }
func (r Reg) Remove(k string) string    { delete(r, k); return "rm" }
func (r Reg) ContainsKey(k string) bool { return !func() bool { _, ok := r[k]; return ok }() }
func (r Reg) TryGetValue(k string) int  { return -1 }
func (r Reg) Clear()                    { r["cleared"] = 1 }
func (r Reg) Count() int                { return 1000 }
func (r Reg) Keys() []string            { return []string{"k"} }
func (r Reg) Values() []int             { return []int{5} }
func (r Reg) Get(k string) int          { return r[k] + 1 }
func (r Reg) Set(k string, v int)       { r[k] = v + 1 }
func (r Reg) Contains(k string) string  { return "c" + k }
func (r Reg) Length() int               { return 3 }

type Num int

func (n Num) CompareTo(o Num) int { return 9 }
func (n Num) Equals(o Num) bool   { return false }
func (n Num) ToString() string    { return "num" }
func (n Num) Value() int          { return int(n) * 2 }
func (n Num) GetHashCode() int    { return 3 }
func (n Num) Parse(s string) int  { return len(s) }
func (n Num) Val() int            { return 6 }

type Str string

func (s Str) Length() int             { return 50 }
func (s Str) Substring(i int) string  { return "sub" }
func (s Str) Contains(o string) bool  { return false }
func (s Str) ToUpper() string         { return "up" }
func (s Str) Split(o string) int      { return 4 }
func (s Str) Trim() string            { return "tr" }
func (s Str) Equals(o Str) bool       { return false }
func (s Str) Clone() string           { return "cl" }
func (s Str) Slice(a, b int) string   { return "sl" }
func (s Str) IndexOf(o string) int    { return -7 }
func (s Str) CompareTo(o Str) int     { return 8 }

type Pipe chan int

func (p Pipe) Send(v int)      { p <- v * 100 }
func (p Pipe) Receive() int    { return <-p + 1 }
func (p Pipe) Close() string   { return "not closed" }
func (p Pipe) Length() int     { return 11 }
func (p Pipe) Received() int   { return 12 }
func (p Pipe) Sending() int    { return 13 }
func (p Pipe) TrySend(v int) bool { return false }

type Vec [3]int

func (v Vec) Length() int        { return 33 }
func (v Vec) Clone() Vec         { return Vec{9} }
func (v Vec) Equals(o Vec) bool  { return false }
func (v Vec) Count() int         { return 34 }
func (v Vec) Slice(a, b int) int { return a*10 + b }
func (v Vec) IndexOf(i int) int  { return -9 }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	f()
}

type closer struct{}

func (closer) Close() error { fmt.Println("closed"); return nil }

func open(fail bool) (io.Closer, error) {
	if fail {
		return nil, errors.New("fail")
	}
	return closer{}, nil
}

func main() {
	_ = strings.ToUpper
	n := Names{"x", "y"}
	fmt.Println(n.Length(), n.Count(), n.Append("q"), n.Slice(0, 1), n.ToArray(), n.Clone(), n.IndexOf("x"), n.Contains("x"), n.ToString(), n.Equals(n), n.CopyTo(n), n.Low(), n.High(), n.Capacity(), n.IsEmpty(), n.Array(), n.Source())
	r := Reg{}
	r.Add("a", 1)
	fmt.Println(r, r.ContainsKey("a"), r.TryGetValue("a"), r.Count(), r.Keys(), r.Values(), r.Get("a"), r.Contains("a"), r.Length())
	r.Set("a", 5)
	fmt.Println(r, r.Remove("a"), r)
	r.Clear()
	fmt.Println(r)
	a := Num(4)
	fmt.Println(a.CompareTo(4), a.Equals(4), a.ToString(), a.Value(), a.GetHashCode(), a.Parse("abc"), a.Val())
	s := Str("hello")
	fmt.Println(s.Length(), s.Substring(1), s.Contains("h"), s.ToUpper(), s.Split("l"), s.Trim(), s.Equals(s), s.Clone(), s.Slice(0, 1), s.IndexOf("h"), s.CompareTo(s))
	p := make(Pipe, 3)
	p.Send(2)
	fmt.Println(p.Receive(), p.Close(), p.Length(), p.Received(), p.Sending(), p.TrySend(1), len(p))
	v := Vec{1, 2, 3}
	fmt.Println(v.Length(), v.Clone(), v.Equals(v), v.Count(), v.Slice(1, 2), v.IndexOf(1))
	try("defer nil iface", func() {
		c, err := open(true)
		defer c.Close()
		fmt.Println("side effect", err)
	})
	try("go nil func arg", func() {
		var c io.Closer
		defer func() { fmt.Println("outer defer") }()
		defer c.Close()
		fmt.Println("side effect 2")
	})
	try("defer nil func", func() {
		var g func()
		defer g()
		fmt.Println("side effect 3")
	})
	try("defer nil ptr value recv", func() {
		var c *closer
		defer c.Close()
		fmt.Println("side effect 4")
	})
	if len(os.Args) > 1 {
		os.Exit(3)
	}
}

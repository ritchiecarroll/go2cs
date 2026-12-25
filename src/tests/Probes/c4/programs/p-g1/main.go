package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// names a Go program commonly uses that also mean something in C# or golib
type Attribute struct{ Name, Value string }
type Delegate func(int) int
type Enum int
type Array []int
type Tuple struct{ Item1, Item2 int }
type Nullable struct{ HasValue bool }
type Random struct{ seed int }
type Timer struct{ n int }
type Stream interface{ Read() string }
type Event struct{ Handler func(Event) string }
type Lazy func() int
type DateTime struct{ Ticks int64 }
type Buffer struct{ b []byte }
type Environment map[string]string
type Predicate func(int) bool
type Comparison func(a, b int) int
type EventHandler func(sender any, args ...string) string
type IDisposable interface{ Dispose() }
type Version struct{ Major, Minor int }
type Memory struct{ data [4]byte }
type Activator struct{}
type Half float32
type Char rune
type Byte byte
type Int32 int32
type Boolean bool
type Void struct{}
type Unsafe struct{ p int }
type Interlocked int
type GC struct{ live int }
type Monitor struct{ up bool }
type Program struct{ Main string }
type Main struct{ x int }
type Kind uint
type Slice struct{ lo, hi int }
type Map map[string]int
type Channel chan int
type Error struct{ msg string }
type Complex struct{ re, im float64 }
type Rune struct{ r rune }
type Defer struct{ n int }
type Panic struct{ v any }

func (e *Error) Error() string       { return "E:" + e.msg }
func (t *Timer) Dispose()            { t.n = -1 }
func (v Version) CompareTo(o Version) int { return v.Major - o.Major }
func (r *Random) Next() int          { r.seed = r.seed*31 + 7; return r.seed }
func (m Map) Keys() []string {
	var k []string
	for s := range m {
		k = append(k, s)
	}
	sort.Strings(k)
	return k
}
func (e Enum) String() string { return "enum" + fmt.Sprint(int(e)) }

func apply(xs []int, f func(int) int) (out []int) {
	for _, x := range xs {
		out = append(out, f(x))
	}
	return
}
func each(xs []int, f func(int))           { for _, x := range xs { f(x) } }
func filter(xs []int, p func(int) bool) []int {
	var o []int
	for _, x := range xs {
		if p(x) {
			o = append(o, x)
		}
	}
	return o
}
func guard(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &Error{fmt.Sprint(r)}
		}
	}()
	f()
	return nil
}

func array(n int) int   { return n + 1 }
func slice(n int) int   { return n + 2 }
func channel(n int) int { return n + 3 }
func fmt_(n int) int    { return n + 4 }
func nint(n int) int    { return n + 5 }
func any_(n int) int    { return n + 6 }
func typeof(n int) int  { return n + 8 }
func main_()            { fmt.Println("main_") }
func AreEqual(a, b int) bool { return a != b }
func ToString(v any) string  { return "TS" }
func GetType() string        { return "GT" }

func main() {
	fmt.Println(Attribute{"a", "b"}, Delegate(func(i int) int { return i * 2 })(4), Enum(3), Array{1, 2}, Tuple{1, 2}.Item2, Nullable{true}.HasValue)
	r := &Random{1}
	fmt.Println(r.Next(), r.Next())
	t := &Timer{5}
	var d IDisposable = t
	d.Dispose()
	fmt.Println(t.n, Event{func(e Event) string { return "h" }}.Handler(Event{}), Lazy(func() int { return 9 })(), DateTime{7}.Ticks)
	fmt.Println(Environment{"a": "b"}["a"], Predicate(func(i int) bool { return i > 1 })(2), Comparison(func(a, b int) int { return a - b })(5, 3), EventHandler(func(s any, a ...string) string { return strings.Join(a, "-") })(nil, "x", "y"))
	fmt.Println(Version{2, 1}.CompareTo(Version{1, 9}), Memory{[4]byte{1}}, Activator{}, Half(1.5), Char('a'), Byte(255) == 255, Int32(-1)>>1, Boolean(true), Void{}, Unsafe{1}, Interlocked(2)+1, GC{3}, Monitor{true})
	fmt.Println(Program{"p"}, Main{1}, Kind(3), Slice{1, 2}, Map{"z": 1, "y": 2}.Keys(), Complex{1, 2}, Rune{'x'}, Defer{1}, Panic{"v"})
	ch := make(Channel, 1)
	ch <- 4
	fmt.Println(<-ch, guard(func() { panic("oops") }), guard(func() {}))
	tot := 0
	each([]int{1, 2, 3}, func(i int) { tot += i })
	fmt.Println(tot, apply([]int{1, 2}, func(i int) int { return i * i }), filter([]int{1, 2, 3}, func(i int) bool { return i%2 == 1 }))
	fmt.Println(array(1), slice(1), channel(1), fmt_(1), nint(1), any_(1), typeof(1), AreEqual(1, 2), ToString(1), GetType())
	main_()
	{
		value, object, params, out, ref, base, lock, is, as, checked, fixed, event, operator, implicit, sizeof := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15
		fmt.Println(value + object + params + out + ref + base + lock + is + as + checked + fixed + event + operator + implicit + sizeof)
		slice, array, builtin, golib, System, go2cs, ptr, error_, nil_, self := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10
		fmt.Println(slice + array + builtin + golib + System + go2cs + ptr + error_ + nil_ + self)
	}
	{
		len, cap, copy, print, max := "len", 2, 3.5, 'p', []int{1}
		fmt.Println(len, cap, copy, print, max)
	}
	{
		os := os.Args[:0]
		strings := strings.ToUpper("s")
		fmt.Println(os, strings)
	}
	{
		var string_ = "s"
		error := Error{"local"}
		byte := 300
		int32 := "i"
		fmt.Println(string_, error.msg, byte, int32)
	}
	var err error = &Error{"m"}
	switch e := err.(type) {
	case *Error:
		fmt.Println("mine", e.msg)
	}
}

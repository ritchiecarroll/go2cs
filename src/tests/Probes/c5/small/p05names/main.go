package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

type Task struct {
	Id        int
	Name      string
	Type      Type
	Done      bool
	object    any
	params    []string
	namespace string
	event     func(sender any, args ...string) string
	Count     int
	Length    int
	Value     *int
}
type Type int
type Console struct{ Out strings.Builder }
type Exception struct{ Message string }
type List struct {
	Items []Task
	Next  *List
}
type Action func(int) int
type Random struct{ Seed int64 }
type Object struct{ String string }
type Point struct{ X, Y int }
type Dictionary map[string]List
type Func struct{ Func func() Func }
type Attribute interface{ Equals(o any) bool }
type Exception2 = Exception
type T struct{ T int }
type main_ struct{ main int }
type Enum uint8

const (
	Default Enum = iota
	Null
	Void
)

func (e Exception) Error() string        { return "ex: " + e.Message }
func (p Point) Equals(o any) bool        { q, ok := o.(Point); return ok && p == q }
func (p Point) GetHashCode() int         { return p.X*31 + p.Y }
func (p Point) ToString() string         { return fmt.Sprintf("%d/%d", p.X, p.Y) }
func (p *Point) GetType() string         { return "point" }
func (c *Console) WriteLine(s ...string) { c.Out.WriteString(strings.Join(s, " ") + "\n") }
func (l *List) Add(t Task) *List         { l.Items = append(l.Items, t); return l }
func (l List) Length() int               { return len(l.Items) }
func (l List) Count() (count int) {
	for range l.Items {
		count++
	}
	return count
}
func (t Task) Finalize() string   { return "fin " + t.Name }
func (t *Task) Dispose()          { t.Done = true }
func (a Action) Invoke(x int) int { return a(x) + 1 }
func (T) Clone() string           { return "clone" }
func (o Object) MemberwiseClone() Object { return o }
func (e Enum) HasFlag(f Enum) bool { return e&f == f }

func lock(this int, base ...int) (ref, out int) {
	for _, in := range base {
		ref += in
	}
	out = this
	return
}
func checked(is bool, as string) (result string) {
	if is {
		result = as
	}
	return
}
func Main() string                 { return "Main" }
func object(object any) any        { return object }
func delegate(f func(int) int) int { return f(2) }
func Write(value ...any) string    { return fmt.Sprint(value...) }

func main() {
	new := func(class string) *Task { return &Task{Name: class, params: []string{class}, namespace: "ns"} }
	static, virtual := new("a"), new("b")
	static.Dispose()
	static.event = func(sender any, args ...string) string { return fmt.Sprint(sender, len(args)) }
	fmt.Println(static.Name, virtual.Done, static.Done, static.event(1, "x", "y"), static.Finalize(), virtual.event == nil)
	ref, out := lock(5, 1, 2, 3)
	fmt.Println(ref, out, checked(true, "yes"), Main(), object(3), delegate(func(x int) int { return x * x }))
	string_ := "s"
	var decimal, double, float, long, short, sbyte, char, bool_ = 1, 2, 3, 4, 5, 6, 'c', true
	fmt.Println(string_, decimal+double+float+long+short+sbyte, char, bool_)
	foreach := []int{3, 1, 2}
	while, do := 0, 0
	for _, each := range foreach {
		while += each
		do++
	}
	sort.Ints(foreach)
	fmt.Println(foreach, while, do)
	var public, private, protected, internal, sealed, abstract, override, readonly, volatile, unsafe, fixed, using, try, catch, finally, throw, null, void, operator, implicit, explicit, extern, typeof, sizeof, stackalloc, params int
	public, private = 1, 2
	protected += public
	internal--
	sealed, abstract, override, readonly, volatile, unsafe, fixed, using = 1, 1, 1, 1, 1, 1, 1, 1
	try, catch, finally, throw, null, void, operator, implicit, explicit, extern, typeof, sizeof, stackalloc, params = 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1
	fmt.Println(public + private + protected + internal + sealed + abstract + override + readonly + volatile + unsafe + fixed + using + try + catch + finally + throw + null + void + operator + implicit + explicit + extern + typeof + sizeof + stackalloc + params)
	var await, async, yield, dynamic, record, init, get, set, value, where, when, nameof, partial, from, select_, field, required, file, scoped, with, and, or, not, nint, args, global, var_ = 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27
	fmt.Println(await + async + yield + dynamic + record + init + get + set + value + where + when + nameof + partial + from + select_ + field + required + file + scoped + with + and + or + not + nint + args + global + var_)
	func(enum, struct_, interface_, event string) { fmt.Println(enum, struct_, interface_, event) }("e", "s", "i", "v")
	l := &List{}
	l.Add(*static).Add(Task{Name: "z", Type: 3, Count: 4, Length: 5})
	l.Next = &List{Items: l.Items[:1]}
	fmt.Println(l.Length(), l.Count(), l.Next.Count(), l.Items[1].Count, l.Items[1].Length, l.Items[1].Type)
	c := Console{}
	c.WriteLine("hello", "world")
	fmt.Print(c.Out.String())
	var err error = Exception{"bad"}
	var err2 error = Exception2{Message: "bad"}
	fmt.Println(err, err == err2, err != nil)
	p := Point{1, 2}
	var at Attribute = p
	fmt.Println(p.Equals(Point{1, 2}), at.Equals(3), p.GetHashCode(), p.ToString(), p.GetType(), p)
	d := Dictionary{"k": *l}
	fmt.Println(len(d["k"].Items), d["k"].Next.Items[0].Name, len(d["q"].Items))
	a := Action(func(i int) int { return i * 2 })
	fmt.Println(a(3), a.Invoke(3), T{4}.T, T{}.Clone(), main_{5}.main, Null, Void.HasFlag(Null), Object{"o"}.MemberwiseClone().String)
	r := Random{42}
	Next := rand.New(rand.NewSource(r.Seed)).Intn(1000)
	fmt.Println(Next, Write("a", 1, 2, "b"))
	{
		len := func(s string) int { return 99 }
		cap, copy, append := 1, 2, 3
		true := false
		nil := 0
		int := 5
		fmt.Println(len("x"), cap+copy+append, true, nil, int)
	}
	max, min := 1, 2
	print := fmt.Sprintln
	fmt.Print(print(max, min), len("abc"))
	var System, Collections, go_, golib, builtin, main1 = 1, 2, 3, 4, 5, 6
	fmt.Println(System, Collections, go_, golib, builtin, main1)
	dT, x1, _x, X := 1.5, 2, 3, 4
	fmt.Println(dT, x1, _x, X)
}

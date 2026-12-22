package main

import (
	"fmt"
	"strings"

	"WitnessMethodValue/flow"
)

// highest is a lattice of ints with a bottom of its own.
type highest struct{ bottom int }

func (h highest) Ident() int           { return h.bottom }
func (h highest) Equals(a, b int) bool { return max(a, h.bottom) == max(b, h.bottom) }
func (h highest) Merge(a, b int) int   { return max(a, b, h.bottom) }

// row holds an array, which Go copies with the receiver.
type row struct {
	name  string
	cells [2]int
}

func (r row) Name() string { return fmt.Sprint(r.name, r.cells) }
func (r row) Log(sep string, parts ...int) (string, int) {
	out := []string{r.name}
	for _, part := range parts {
		out = append(out, fmt.Sprint(part+r.cells[0]))
	}
	return strings.Join(out, sep), len(parts)
}

type box struct{ label string }

func (b *box) Name() string { return "box " + b.label }
func (b *box) Log(sep string, parts ...int) (string, int) {
	return b.label + sep + fmt.Sprint(parts), len(parts)
}

// slot is keep's constraint.
type slot interface {
	Name() string
	Log(sep string, parts ...int) (string, int)
}

// keep holds a T, so its methods go through a witness.
type keep[T slot] struct {
	slot T
	all  []T
	read int
}

func (k *keep[T]) next() T {
	k.read++
	return k.all[k.read%len(k.all)]
}

// boxes names keep over a pointer.
type boxes = keep[*box]

func twice(f func() string) string { return f() + "|" + f() }

type namer func() string

func (k *keep[T]) values(other T) {
	f := k.slot.Name
	g := other.Name
	var h func(string, ...int) (string, int) = other.Log
	k.slot, other = other, k.slot
	fmt.Println(f(), g(), k.slot.Name(), other.Name())
	fmt.Println(h("-", 1, 2))
	h = k.slot.Log
	fmt.Println(h("+"))

	fmt.Println(twice(k.next().Name), k.read)
	once := k.next().Name
	fmt.Println(once(), once(), k.read)

	named := namer(other.Name)
	fmt.Println(named())

	var boxed any = other.Name
	fmt.Println(boxed.(func() string)())

	list := []func() string{k.slot.Name, k.all[0].Name, other.Name}
	k.all[0] = other
	for _, name := range list {
		fmt.Print(name(), " ")
	}
	fmt.Println()

	if len(k.all) > 1 && twice(k.all[1].Name) != "" {
		fmt.Println("operand", k.all[1].Name())
	}

	nested := func(t T) func() string {
		late := t.Name
		t = k.all[1]
		return func() string { return late() + "/" + t.Name() }
	}
	fmt.Println(nested(other)())

	defer func(name func() string) { fmt.Println("deferred", name()) }(other.Name)
	defer fmt.Println("argument", twice(k.slot.Name))
	other = k.all[1]

	expr := T.Name
	fmt.Println("expression", expr(other))
}

func noted(s string) string {
	fmt.Print("[", s, "]")
	return s
}

func pair(s string, f func() string) string { return s + "|" + twice(f) }

// order takes method values where their receiver is evaluated once, in Go's order.
func (k *keep[T]) order() {
	fmt.Println(pair(noted(k.next().Name()), k.next().Name), k.read)
	s, f := noted(k.next().Name()), k.next().Name
	fmt.Println(s, twice(f), k.read)

	switch twice(k.next().Name) {
	case "":
		fmt.Println("empty")
	default:
		fmt.Println("tag", k.read)
	}
	switch any(k.next().Name).(type) {
	case func() string:
		fmt.Println("type tag", k.read)
	}

	fmt.Println(any(k.slot.Name).(func() string)(), any(namer(k.slot.Name)).(namer)(), (func() string)(k.slot.Name)())
	fmt.Println(any(k.slot.Log).(func(string, ...int) (string, int))("-", 1, 2))
	fmt.Println(logged(k.slot.Log), logged(k.next().Log), k.read)
	fmt.Println(k.slot.Name != nil, nil == k.next().Name, (k.slot.Name) != nil, any(k.slot.Name) != nil, k.read)
}

func logged(log func(string, ...int) (string, int)) string {
	text, count := log("+", 5, 6)
	return fmt.Sprint(text, count)
}

// plain does the same with receivers that need no witness.
func plain(r row, b *box, s slot) {
	fmt.Println(any(r.Name).(func() string)(), any(b.Name).(func() string)(), any(s.Name).(func() string)())
	fmt.Println(any(r.Log).(func(string, ...int) (string, int))("-", 1, 2))
	fmt.Println(logged(r.Log), logged(b.Log), logged(s.Log))
	fmt.Println((func() string)(r.Name)(), (func() string)(b.Name)(), (func() string)(s.Name)())
	fmt.Println(r.Name != nil, b.Name == nil, nil != s.Name, (r.Name) != nil, any(b.Name) != nil)
}

type setter[T any] interface {
	*T
	Set(string)
	Name() string
}

func (b *box) Set(label string) { b.label = label }

func fill[T any, PT setter[T]](labels []string) []T {
	out := make([]T, len(labels))
	for i, label := range labels {
		set := PT(&out[i]).Set
		set(label)
		p := PT(&out[i])
		name := p.Name
		p = nil
		fmt.Println(name(), p == nil)
	}
	return out
}

func main() {
	ints := flow.Over[string](highest{3})
	fmt.Println(ints.Equals(map[string]int{"a": 1}, map[string]int{"a": 2}), ints.Equals(map[string]int{"a": 1}, map[string]int{"a": 4}))
	merge := ints.Merge()
	ints.Replace(highest{9})
	fmt.Println(merge(1, 2), ints.Merge()(1, 2))

	fmt.Println(flow.SameScores(map[string]int{"a": -1}, map[string]int{"a": 0}), flow.SameScores(nil, map[string]int{"a": 0}))

	rows := []row{{"a", [2]int{1, 2}}, {"b", [2]int{3, 4}}}
	names, logs := flow.Names(rows)
	rows[0].cells[0] = 100
	rows[1].name = "changed"
	rows[1].cells[0] = 200
	fmt.Println(names[0](), names[1]())
	fmt.Println(logs[1](", ", 5, 6))

	kr := &keep[row]{slot: row{"slot", [2]int{7, 8}}, all: rows}
	kr.values(row{"other", [2]int{9, 10}})

	list := []*box{{"one"}, {"two"}}
	bnames, _ := flow.Names(list)
	list[0].label = "renamed"
	fmt.Println(bnames[0](), bnames[1]())
	kb := &boxes{slot: &box{"slot"}, all: list}
	kb.values(&box{"other"})

	ks := &keep[slot]{slot: rows[0], all: []slot{list[0], rows[1]}}
	ks.values(list[1])

	kr.order()
	kb.order()
	ks.order()
	plain(rows[0], list[0], list[1])

	fmt.Println(len(fill[box]([]string{"p", "q"})))

	func() {
		defer func() { fmt.Println("recovered", recover() != nil) }()
		var none flow.Slot
		_, _ = flow.Names([]flow.Slot{none})
		fmt.Println("not reached")
	}()

	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		empty := &keep[slot]{}
		empty.values(nil)
		fmt.Println("not reached")
	}()
}

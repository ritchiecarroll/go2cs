# writes pr3/main.go: what a slot holds after reflect put a channel into it: its %T and which of the three channel types it asserts to.
use strict;
my @types = (['bi', 'chan int'], ['so', 'chan<- int'], ['ro', '<-chan int']);
print <<'GO';
// What a slot holds after reflect put a channel into it: its %T, and which of chan int, chan<- int and <-chan int it
// asserts to. In Go the answer is the slot's own type whatever went in, or the panic.
package main

import (
	"fmt"
	"reflect"
)

var base = make(chan int, 1)

func what(x any) string {
	_, a := x.(chan int)
	_, b := x.(chan<- int)
	_, c := x.(<-chan int)
	return fmt.Sprintf("%T %v %v %v", x, a, b, c)
}

type T struct{}

type slot struct {
	name string
	do   func(v reflect.Value) string
}

var key = reflect.ValueOf("k")

func one(v reflect.Value) []reflect.Value { return []reflect.Value{v} }

GO
for my $t (@types) { my ($n, $ty) = @$t; my $b = <<'GO';
func f_$n(c $ty) string      { return what(c) }
func fv_$n(cs ...$ty) string { return what(cs[0]) }
func (T) M$n(c $ty) string   { return what(c) }

var slots_$n = []slot{
	{"declared func", func(v reflect.Value) string { return reflect.ValueOf(f_$n).Call(one(v))[0].String() }},
	{"func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c $ty) string { return what(c) }).Call(one(v))[0].String()
	}},
	{"bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.M$n).Call(one(v))[0].String() }},
	{"method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("M$n").Call(one(v))[0].String() }},
	{"variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_$n).Call(one(v))[0].String() }},
	{"slice element", func(v reflect.Value) string {
		s := make([]$ty, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return what(s[0]) + " | " + reflect.ValueOf(s).Index(0).Type().String() + " | " + what(reflect.ValueOf(s).Index(0).Interface())
	}},
	{"struct field", func(v reflect.Value) string {
		var h struct{ F $ty }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return what(h.F) + " | " + reflect.ValueOf(h).Field(0).Type().String() + " | " + what(reflect.ValueOf(h).Field(0).Interface())
	}},
	{"map entry", func(v reflect.Value) string {
		m := map[string]$ty{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return what(m["k"]) + " | " + what(reflect.ValueOf(m).MapIndex(key).Interface())
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]$ty(nil)), v).Interface().([]$ty)
		return what(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan ($ty), 1)
		reflect.ValueOf(cc).Send(v)
		return what(<-cc)
	}},
}

GO
$b =~ s/\$ty/$ty/g; $b =~ s/\$n/$n/g; print $b; }
print <<'GO';
var sources = []struct {
	name string
	mk   func() reflect.Value
}{
	{"chan int", func() reflect.Value { return reflect.ValueOf(base) }},
	{"chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(base)) }},
	{"<-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(base)) }},
	{"nil chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(nil)) }},
	{"nil <-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(nil)) }},
	{"chan<- int by Convert", func() reflect.Value {
		return reflect.ValueOf(base).Convert(reflect.ChanOf(reflect.SendDir, reflect.TypeOf(0)))
	}},
	{"<-chan int returned by a call", func() reflect.Value {
		return reflect.ValueOf(func() <-chan int { return base }).Call(nil)[0]
	}},
	{"chan int made by MakeChan", func() reflect.Value { return reflect.MakeChan(reflect.TypeOf(base), 1) }},
}

func run(slotType string, slots []slot) {
	for _, sl := range slots {
		for _, src := range sources {
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("%s <- %s; %s: PANIC %v\n", slotType, src.name, sl.name, r)
					}
				}()
				fmt.Printf("%s <- %s; %s: %s\n", slotType, src.name, sl.name, sl.do(src.mk()))
			}()
		}
	}
}

func main() {
GO
for my $t (@types) { print "\trun(\"$t->[1]\", slots_$t->[0])\n" }
print "}\n";

# writes pr1/main.go: a channel of each direction (17 sources) put by reflect into a slot of each direction (6 slot
# types x 26 kinds of slot); each unit says what the slot then does, or the panic.
use strict;
my @types = (['bi', 'chan int', 'useBoth'], ['so', 'chan<- int', 'useSend'], ['ro', '<-chan int', 'useRecv'],
             ['nso', 'SendOnly', 'useSend'], ['nro', 'RecvOnly', 'useRecv'], ['nbi', 'TwoWay', 'useBoth']);
print <<'GO';
// A channel of each direction, put by reflect into a slot of each direction. One line a unit: what the slot's owner
// can then do with it, or the panic.
package main

import (
	"fmt"
	"reflect"
)

type SendOnly chan<- int
type RecvOnly <-chan int
type TwoWay chan int

var base = make(chan int, 1)

func useBoth(c chan int) string {
	if c == nil {
		return "nil"
	}
	c <- 9
	return fmt.Sprint("both ", <-c)
}

func useSend(c chan<- int) string {
	if c == nil {
		return "nil"
	}
	c <- 7
	return fmt.Sprint("sent ", <-base)
}

func useRecv(c <-chan int) string {
	if c == nil {
		return "nil"
	}
	base <- 8
	return fmt.Sprint("got ", <-c)
}

type T struct{}

type holder struct {
	B chan int
	S chan<- int
	R <-chan int
}

type slot struct {
	name string
	do   func(v reflect.Value) string
}

var key = reflect.ValueOf("k")

func one(v reflect.Value) []reflect.Value { return []reflect.Value{v} }

GO
for my $t (@types) { my ($n, $ty, $u) = @$t; my $M = 'M' . $n;
my $b = <<'GO';
func f_$n(c $ty) string         { return $u(c) }
func fv_$n(cs ...$ty) string    { return $u(cs[0]) }
func fx_$n(s string, c $ty) string { return s + $u(c) }
func (T) $M(c $ty) string       { return $u(c) }
func (*T) P$M(c $ty) string     { return $u(c) }

type I_$n interface{ $M(c $ty) string }

var slots_$n = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_$n).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c $ty) string { return $u(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_$n).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("$M").Call(one(v))[0].String() }},
	{"call a pointer method by name", func(v reflect.Value) string { return reflect.ValueOf(&T{}).MethodByName("P$M").Call(one(v))[0].String() }},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.$M).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.$M).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("$M")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_$n = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("$M").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_$n = T{}
		return reflect.ValueOf(i.$M).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_$n), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf($u(args[0].Interface().($ty)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_$n).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]$ty, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return $u(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]$ty
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return $u(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F $ty }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return $u(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F $ty }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return $u(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c $ty
		reflect.ValueOf(&c).Elem().Set(v)
		return $u(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*$ty)(nil)).Elem())
		p.Elem().Set(v)
		return $u(*(p.Interface().(*$ty)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]$ty{make([]$ty, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return $u(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]$ty(nil)), 1, 1)
		s.Index(0).Set(v)
		return $u(s.Interface().([]$ty)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]$ty{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return $u(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]$ty(nil)))
		m.SetMapIndex(key, v)
		return $u(m.Interface().(map[string]$ty)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]$ty(nil)), v).Interface().([]$ty)
		return $u(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan ($ty), 1)
		reflect.ValueOf(cc).Send(v)
		return $u(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return $u(v.Convert(reflect.TypeOf((*$ty)(nil)).Elem()).Interface().($ty))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.($ty)
		if !ok {
			return "not this type"
		}
		return $u(c)
	}},
}

GO
$b =~ s/\$M/$M/g; $b =~ s/\$ty/$ty/g; $b =~ s/\$u/$u/g; $b =~ s/\$n/$n/g; print $b;
}
print <<'GO';
type source struct {
	name string
	mk   func() reflect.Value
}

var sources = []source{
	{"chan int", func() reflect.Value { return reflect.ValueOf(base) }},
	{"chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(base)) }},
	{"<-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(base)) }},
	{"SendOnly", func() reflect.Value { return reflect.ValueOf(SendOnly(base)) }},
	{"RecvOnly", func() reflect.Value { return reflect.ValueOf(RecvOnly(base)) }},
	{"TwoWay", func() reflect.Value { return reflect.ValueOf(TwoWay(base)) }},
	{"chan int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(0) }},
	{"chan<- int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(1) }},
	{"<-chan int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(2) }},
	{"<-chan int out of a slice", func() reflect.Value { return reflect.ValueOf([]<-chan int{base}).Index(0) }},
	{"chan<- int out of a map", func() reflect.Value {
		return reflect.ValueOf(map[int]chan<- int{0: base}).MapIndex(reflect.ValueOf(0))
	}},
	{"<-chan int received from a channel", func() reflect.Value {
		cc := make(chan (<-chan int), 1)
		cc <- base
		v, _ := reflect.ValueOf(cc).Recv()
		return v
	}},
	{"<-chan int returned by a call", func() reflect.Value {
		return reflect.ValueOf(func() <-chan int { return base }).Call(nil)[0]
	}},
	{"chan<- int by Convert", func() reflect.Value {
		return reflect.ValueOf(base).Convert(reflect.ChanOf(reflect.SendDir, reflect.TypeOf(0)))
	}},
	{"nil chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(nil)) }},
	{"nil <-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(nil)) }},
	{"chan string", func() reflect.Value { return reflect.ValueOf(make(chan string, 1)) }},
}

var unit int

func run(slotType string, slots []slot) {
	for _, sl := range slots {
		for _, src := range sources {
			unit++
			for len(base) > 0 {
				<-base
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("%04d %s <- %s; %s: PANIC %v\n", unit, slotType, src.name, sl.name, r)
					}
				}()
				fmt.Printf("%04d %s <- %s; %s: %s\n", unit, slotType, src.name, sl.name, sl.do(src.mk()))
			}()
		}
	}
}

func main() {
GO
for my $t (@types) { print "\trun(\"$t->[1]\", slots_$t->[0])\n" }
print "}\n";

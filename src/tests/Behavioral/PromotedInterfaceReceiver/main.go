package main

import (
	"fmt"
	"io"
	"strings"
)

// A method that a struct has from an embedded INTERFACE, taken where C# has it as an extension of the struct's value alone:
// as a method value, through a constrained type parameter, and through a pointer to a struct that embeds a defined type.

type Speaker interface{ Speak(x int) string }
type Closer interface{ Close() string }

type SpeakCloser interface {
	Speaker
	Closer
}

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog", d.n, " ", x) }
func (d dog) Close() string      { return fmt.Sprint("dog", d.n, " closed") }

// The struct has one method of the interface itself, so it implements the interface through its pointer only.
type kennel struct {
	SpeakCloser
	id int
}

func (k *kennel) Close() string { k.id++; return fmt.Sprint("kennel ", k.id) }

type body struct {
	io.ReadCloser
	closed int
}

func (b *body) Close() error { b.closed++; return nil }

type wrap struct {
	Speaker
	id int
}

type defined wrap

func (d *defined) Id() int { return d.id }

type outer struct {
	defined
	name string
}

type through struct {
	*defined
	name string
}

type plain struct{ wrap }

type generic[V any] struct {
	wrap
	v V
}

func say[T Speaker](t T, x int) string { return t.Speak(x) }

type box[T Speaker] struct{ held T }

func (b box[T]) Say(x int) string { return b.held.Speak(x) }

func methodValues() {
	k := kennel{dog{1}, 10}
	speak, stop := k.Speak, k.Close
	defer func(f func(int) string) { fmt.Println("deferred", f(3)) }(k.Speak)
	defer k.Speak(4)
	k.SpeakCloser = dog{2}
	fmt.Println(speak(1), k.Speak(2), stop(), k.id)

	b := body{io.NopCloser(strings.NewReader("abcdef")), 0}
	read := b.Read
	b.ReadCloser = io.NopCloser(strings.NewReader("xyz"))
	buf := make([]byte, 2)
	n, err := read(buf)
	fmt.Println(n, err, string(buf))
	n, err = b.Read(buf)
	fmt.Println(n, err, string(buf), b.Close(), b.closed)

	d := defined{dog{3}, 30}
	fromValue, fromPointer := d.Speak, (&d).Speak
	d.Speaker = dog{4}
	fmt.Println(fromValue(1), fromPointer(2), d.Speak(3), d.Id())

	speakers := []func(int) string{plain{wrap{dog{5}, 50}}.Speak, outer{d, "o"}.Speak}
	fmt.Println(speakers[0](1), speakers[1](2))
}

func nilInterface() {
	defer func() { fmt.Println("taken from a nil interface:", recover() != nil) }()
	var k kennel
	f := k.Speak
	fmt.Println("not reached", f != nil)
}

func typeParameters() {
	w := &wrap{dog{6}, 60}
	fmt.Println(say(w, 1), say(*w, 2), say(&kennel{dog{7}, 0}, 3))
	fmt.Println(box[*wrap]{w}.Say(4), box[*plain]{&plain{*w}}.Say(5), box[*through]{&through{&defined{dog{8}, 80}, "t"}}.Say(6))
	w.Speaker = dog{9}
	fmt.Println(say(w, 7))
}

func definedEmbeds() {
	o := outer{defined{dog{10}, 100}, "o"}
	po := &o
	t := through{&o.defined, "t"}
	pt := &t
	fmt.Println(o.Speak(1), po.Speak(2), t.Speak(3), pt.Speak(4), pt.Id())

	for _, s := range []Speaker{o, po, t, pt, o.defined, &o.defined} {
		fmt.Println(s.Speak(5))
	}
}

func genericEmbeds() {
	g := generic[string]{wrap{dog{11}, 110}, "v"}
	pg := &g
	value, pointer := g.Speak, pg.Speak
	g.Speaker = dog{12}
	fmt.Println(value(1), pointer(2), g.Speak(3), pg.Speak(4), say(pg, 5), say(g, 6), Speaker(pg).Speak(7))
}

func main() {
	methodValues()
	nilInterface()
	typeParameters()
	definedEmbeds()
	genericEmbeds()
}

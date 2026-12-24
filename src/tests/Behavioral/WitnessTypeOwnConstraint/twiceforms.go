package main

import (
	"fmt"

	"WitnessTypeOwnConstraint/lib"
)

// The forms of one method from several interfaces, each called through a type's witness with a pointer and with a value:
// two interfaces, three, one of another package, a method with several results and a variadic parameter, a generic
// interface, and one interface that embeds the other, where there is one declaration and nothing to declare again.
type sender interface {
	Send(to string, words ...string) (int, error)
	Name() string
}

type sender2 interface {
	Send(to string, words ...string) (int, error)
	Size() int
}

type sender3 interface {
	Send(to string, words ...string) (int, error)
	Mark() string
}

type (
	twoSenders interface {
		sender
		sender2
	}
	threeSenders interface {
		sender
		sender2
		sender3
	}
	foreignSender interface {
		sender
		lib.Sender
	}
	foreignTwo interface {
		lib.Sender
		lib.Stamped
		sender3
	}
	maps[K comparable, V any] interface {
		Find(K) (V, bool)
		Len() int
	}
	finds[V any] interface {
		Find(string) (V, bool)
		Name() string
	}
	genericTwo[V any] interface {
		maps[string, V]
		finds[V]
	}
	wider interface {
		sender
		Len() int
	}
	embedsOther interface {
		sender
		wider
	}
)

type two[S twoSenders] struct{ s S }
type three[S threeSenders] struct{ s S }
type foreign[S foreignSender] struct{ s S }
type foreign2[S foreignTwo] struct{ s S }
type lookup[V any, S genericTwo[V]] struct{ s S }
type embeds[S embedsOther] struct{ s S }

func (x two[S]) go1(w ...string) string {
	n, err := x.s.Send("two", w...)
	return fmt.Sprint(n, err, x.s.Size())
}
func (x three[S]) go1() string {
	send := x.s.Send
	n, err := send("three", "a", "b")
	return fmt.Sprint(n, err, x.s.Mark())
}
func (x foreign[S]) go1() string { n, err := x.s.Send("foreign"); return fmt.Sprint(n, err, x.s.Len()) }
func (x foreign2[S]) go1() string {
	n, _ := x.s.Send("foreign2", "c")
	return fmt.Sprint(n, x.s.Mark(), x.s.Label())
}
func (x lookup[V, S]) go1() string {
	v, ok := x.s.Find("k")
	return fmt.Sprintf("%T %v %v %s", v, v, ok, x.s.Name())
}
func (x embeds[S]) go1() string {
	n, err := x.s.Send("embeds", "d")
	return fmt.Sprint(n, err, x.s.Name())
}

type post struct{ sent []string }

func (p *post) Send(to string, words ...string) (int, error) {
	p.sent = append(p.sent, words...)
	return len(p.sent), fmt.Errorf("to %s", to)
}
func (p *post) Name() string              { return "post" }
func (p *post) Label() string             { return "label" }
func (p *post) Size() int                 { return len(p.sent) }
func (p *post) Len() int                  { return -len(p.sent) }
func (p *post) Mark() string              { return "mark" }
func (p *post) Find(k string) (int, bool) { return len(k), true }

type card string

func (c card) Send(to string, words ...string) (int, error) { return len(words), nil }
func (c card) Name() string                                 { return string(c) }
func (c card) Label() string                                { return "card" }
func (c card) Size() int                                    { return len(c) }
func (c card) Len() int                                     { return 1 }
func (c card) Mark() string                                 { return "!" }
func (c card) Find(k string) ([]string, bool)               { return []string{k, string(c)}, false }

func forms[S interface {
	threeSenders
	foreignTwo
	foreignSender
	embedsOther
}](name string, s S) {
	fmt.Println(name, two[S]{s}.go1("x", "y"), two[S]{s}.go1())
	fmt.Println(name, three[S]{s}.go1())
	fmt.Println(name, foreign[S]{s}.go1())
	fmt.Println(name, foreign2[S]{s}.go1())
	fmt.Println(name, embeds[S]{s}.go1())
	fmt.Println(name, lib.Sealed(s).Text(), lib.Seal[S]{S: s}.Text())
}

func twiceForms() {
	p := &post{}
	fmt.Println("pointer", two[*post]{p}.go1("x", "y"), three[*post]{p}.go1(), foreign[*post]{p}.go1(), foreign2[*post]{p}.go1(), embeds[*post]{p}.go1())
	fmt.Println("pointer", lookup[int, *post]{p}.go1(), lib.Sealed(p).Text())
	c := card("c")
	fmt.Println("value", two[card]{c}.go1("x", "y"), three[card]{c}.go1(), foreign[card]{c}.go1(), foreign2[card]{c}.go1(), embeds[card]{c}.go1())
	fmt.Println("value", lookup[[]string, card]{c}.go1(), lib.Sealed(c).Text())
	forms("forms pointer", p)
	forms("forms value", c)
}

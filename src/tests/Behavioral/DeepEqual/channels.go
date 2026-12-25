package main

import (
	"fmt"
	"reflect"
)

// A nil channel of a one-way type in a struct: declared by var, made by a literal, by new, by reflect, cleared, missed in a map.
// All are the same nil channel, whichever way the struct was made.

type watcher struct {
	name string
	done <-chan struct{}
}

type sender struct {
	watcher
	out chan<- string
	all []<-chan int
}

type done <-chan struct{}

type defined struct {
	d done
	n int
}

type nested struct {
	c chan (<-chan int)
	m map[string]chan<- int
	a [2]<-chan int
}

type holder[T any] struct{ v T }

func made() watcher            { return watcher{} }
func namedResult() (w watcher) { return }
func namedSet() (w watcher)    { w.name = "a"; return }
func sameZero[T any](z T) bool { return reflect.DeepEqual(&z, new(T)) }

func channels() {
	var w watcher
	fmt.Println(reflect.DeepEqual(w, watcher{}), reflect.DeepEqual(&w, new(watcher)), reflect.DeepEqual(w, made()), reflect.DeepEqual(w, namedResult()))
	fmt.Println(reflect.DeepEqual(namedResult(), watcher{}), reflect.DeepEqual(namedSet(), watcher{name: "a"}), reflect.DeepEqual(namedSet(), watcher{}))
	w.name = "x"
	fmt.Println(reflect.DeepEqual(w, watcher{name: "x"}), reflect.DeepEqual(append([]watcher{}, w), []watcher{{name: "x"}}))
	fmt.Println(reflect.DeepEqual(map[int]watcher{}[1], watcher{}), reflect.DeepEqual(make([]watcher, 2), []watcher{{}, {}}))
	fmt.Println(reflect.DeepEqual(reflect.Zero(reflect.TypeOf(w)).Interface(), watcher{}), reflect.DeepEqual(reflect.New(reflect.TypeOf(w)).Interface(), &watcher{}))

	var s sender
	fmt.Println(reflect.DeepEqual(s, sender{}), reflect.DeepEqual(s, sender{all: []<-chan int{}}), reflect.DeepEqual(s.watcher, watcher{}))
	var d defined
	fmt.Println(reflect.DeepEqual(d, defined{}), reflect.DeepEqual(&d, &defined{n: 1}))
	var n nested
	fmt.Println(reflect.DeepEqual(n, nested{}), reflect.DeepEqual(nested{m: map[string]chan<- int{"a": nil}}, nested{m: map[string]chan<- int{"a": nil}}))
	var r <-chan int
	fmt.Println(reflect.DeepEqual(map[int]<-chan int{1: nil}, map[int]<-chan int{1: r}), reflect.DeepEqual([]<-chan int{nil}, []<-chan int{r}), reflect.DeepEqual([1]<-chan int{}, [1]<-chan int{r}))
	fmt.Println(reflect.DeepEqual(holder[<-chan int]{}, holder[<-chan int]{v: r}), reflect.DeepEqual(holder[watcher]{}, holder[watcher]{v: watcher{}}))
	fmt.Println(sameZero(w), sameZero(watcher{}), sameZero(s), sameZero(n), sameZero(d))

	// Two channels are equal only when one make made them, whatever the direction of the field.
	c, e := make(chan struct{}), make(chan struct{})
	fmt.Println(reflect.DeepEqual(watcher{done: c}, watcher{done: c}), reflect.DeepEqual(watcher{done: c}, watcher{done: e}), reflect.DeepEqual(watcher{done: c}, watcher{}))
	w = watcher{}
	w.done = c
	fmt.Println(reflect.DeepEqual(w, watcher{done: c}), reflect.DeepEqual(&w, &watcher{done: e}), reflect.DeepEqual(defined{d: c}, defined{d: c}))

	// The type decides first: a one-way view of a channel is not the channel.
	fmt.Println(reflect.DeepEqual(c, (<-chan struct{})(c)), reflect.DeepEqual((<-chan struct{})(c), (<-chan struct{})(c)), reflect.DeepEqual((chan int)(nil), r))
	fmt.Println(reflect.DeepEqual(struct{ c chan int }{}, struct{ c <-chan int }{}), reflect.DeepEqual([]any{c}, []any{(<-chan struct{})(c)}))
}

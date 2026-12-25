package main

import (
	"fmt"
	"reflect"
	"sync"
)

type One[V any] struct {
	mu sync.Mutex
	v  V
}

type Two[V any] struct {
	mu sync.Mutex
	v  V
}

type Three[V any] struct{ v V }

type Plain struct{ mu sync.Mutex }

type Fn[V any] func(V)

// a defer in both
func (o *One[V]) Box(c <-chan V, a [2]V, f func([4]V)) [2]V {
	o.mu.Lock()
	defer o.mu.Unlock()
	return a
}
func (t *Two[V]) Box(c chan V, a [3]V, f func([5]V)) [3]V { t.mu.Lock(); defer t.mu.Unlock(); return a }

// in neither
func (o *One[V]) Ref(c <-chan V, a [2]V, f func([4]V)) [2]V { o.v = a[0]; return a }
func (t *Two[V]) Ref(c chan<- V, a [3]V, f func([5]V)) [3]V { t.v = a[0]; return a }

// in one
func (o *One[V]) Mix(c <-chan V, a [2]V, f func([4]V)) (<-chan V, [2]V) { o.v = a[0]; return c, a }
func (t *Two[V]) Mix(c chan V, a [3]V, f func([5]V)) (chan V, [3]V) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return c, a
}

// beside a value receiver, a plain type, a func type
func (o Three[V]) Val(c <-chan V, a [2]V) [2]V     { return a }
func (t *Two[V]) Val(c chan<- V, a [3]V) [3]V      { t.mu.Lock(); defer t.mu.Unlock(); return a }
func (p *Plain) Non(c <-chan int, a [2]int) [2]int { p.mu.Lock(); defer p.mu.Unlock(); return a }
func (t *Two[V]) Non(c chan<- V, a [3]V) [3]V      { t.mu.Lock(); defer t.mu.Unlock(); return a }
func (f *Fn[V]) Fun(c <-chan V, a [2]V) [2]V       { return a }
func (t *Two[V]) Fun(c chan<- V, a [3]V) [3]V      { t.mu.Lock(); defer t.mu.Unlock(); return a }

// one parameter more, of the other type
func (o *One[V]) Far(c <-chan V) [2]V         { o.mu.Lock(); defer o.mu.Unlock(); return [2]V{} }
func (t *Two[V]) Far(c chan V, o One[V]) [3]V { t.mu.Lock(); defer t.mu.Unlock(); return [3]V{} }

func show(v any) {
	t := reflect.TypeOf(v)
	fmt.Println(t, t.NumMethod())
	for i := range t.NumMethod() {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("  panic", t.Method(i).Name, r)
				}
			}()
			m := t.Method(i)
			fmt.Println(" ", m.Name, m.Type, reflect.ValueOf(v).Method(i).Type())
		}()
	}
}

func main() {
	show(new(One[int]))
	show(new(Two[string]))
	show(Three[int]{})
	show(new(Three[int]))
	show(new(Plain))
	show(new(Fn[int]))
	fmt.Println(reflect.TypeOf((*Two[int]).Box), reflect.TypeOf((*One[int]).Ref))
	fmt.Println(reflect.TypeOf(new(Two[int]).Ref), reflect.TypeOf(new(One[int]).Box))
}

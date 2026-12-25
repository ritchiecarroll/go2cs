// Generic slice, map, channel, array and struct types held to a constraint with a method, given to an interface.
package main

import "fmt"

type Module interface{ Close() error }
type Caller interface{ Call(n int) string }

type list[T Module] []T

func (l list[T]) Call(n int) string { return fmt.Sprint("list", len(l), n) }

type reg[T Module] map[string]T

func (r reg[T]) Call(n int) string { return fmt.Sprint("reg", len(r)+n) }

type pipe[T Module] chan T

func (p pipe[T]) Call(n int) string { return fmt.Sprint("pipe", cap(p), n) }

type box[T Module] struct{ v T }

func (b box[T]) Call(n int) string { return fmt.Sprint("box", b.v.Close(), n) }

type arr[T Module] [2]T

func (a arr[T]) Call(n int) string { return fmt.Sprint("arr", len(a), n) }

type door int

func (d door) Close() error { return nil }

type file struct{ name string }

func (f *file) Close() error { return fmt.Errorf("closed %s", f.name) }

func all[T Module](v T) []Caller {
	return []Caller{list[T]{v}, reg[T]{"k": v}, make(pipe[T], 3), box[T]{v}, arr[T]{v, v}}
}

func main() {
	for i, c := range all(door(1)) {
		fmt.Println(1, c.Call(i))
	}
	for i, c := range all(&file{"f"}) {
		fmt.Println(2, c.Call(i))
	}
	var c Caller = list[door]{1, 2}
	var r Caller = reg[*file]{}
	_, isList := c.(list[door])
	fmt.Println(3, c.Call(0), r.Call(0), isList, fmt.Sprintf("%T %T", c, r))
}

// SlicedLiteralStringSlots guards a slice of a string literal, `"abc"[i:]`, in the slots that take no span. The slice
// renders as a UTF-8 span, `"abc"u8[1..]`, which C# converts to @string wherever the slot is typed @string. An `any`
// slot cannot box a span, an inferred type argument or a tuple element cannot be one, and a range over one yields bytes
// where Go yields runes, so none of those compiled. The literal is cast to @string there, and stays a span everywhere else.
package main

import "fmt"

type entry struct {
	val  any
	name string
}

type box[T any] struct{ v T }

func (b *box[T]) set(v T) { b.v = v }

type sink interface{ put(any, string) string }

type printer struct{}

func (printer) put(a any, s string) string { return fmt.Sprint(a, "/", s) }

func id[T any](v T) T                           { return v }
func count[T any](v ...T) int                   { return len(v) }
func get[K comparable, V any](m map[K]V, k K) V { return m[k] }
func apply[A, B any](a A, f func(A) B) B        { return f(a) }
func show(a ...any)                             { fmt.Println(a...) }
func tail(i int) any                            { return "abcdef"[i:] }
func split(i int) (any, string)                 { return "abcdef"[i:], "abcdef"[:i] }

func main() {
	i := 1

	// Arguments: variadic and declared `any`, a method, an interface method, and typed `string` beside them.
	fmt.Println("hello, world"[7:], "abc"[i:], "abc"[:], "abc"[i:2])
	fmt.Printf("%s %v %q %T\n", "abc"[i:], "abc"[:i], "héllo"[i:], "abc"[i:])
	show("abc"[i:], 1)
	var out sink = printer{}
	fmt.Println(out.put("abc"[i:], "abc"[:i]), printer{}.put("abc"[i:], "abc"[:i]))

	// Inferred type arguments, and explicit ones.
	fmt.Println(id("abc"[i:]), count("abc"[i:], "abc"[:i]), get(map[string]int{"bc": 7}, "abc"[i:]))
	fmt.Println(id[string]("abc"[i:]), id[any]("abc"[i:]))
	fmt.Println(apply(2, func(n int) string { return "abc"[n:] }), apply(2, func(n int) any { return "abc"[n:] }))
	var ba box[any]
	var bs box[string]
	ba.set("abc"[i:])
	bs.set("abc"[i:])
	fmt.Println(ba.v == any(bs.v), box[any]{"abc"[i:]}, box[string]{"abc"[i:]})

	// Declarations, assignments, results, a conversion and a comparison.
	var a, b any = "abc"[i:], "abc"[:i]
	fmt.Println(a, b, tail(3))
	a = "xyz"[i:]
	fmt.Println(a == "yz"[0:], a != "yz"[:i])
	a, b = "abc"[:i], "abc"[i:]
	fmt.Println(a, b)
	fmt.Println(split(2))
	text, isString := any("abc"[i:]).(string)
	fmt.Println(text, isString)

	// Fields, elements, keys and values.
	r := entry{val: "abc"[i:], name: "abc"[:i]}
	r.val = "abc"[:2]
	field := &r.val
	*field = id(*field)
	fmt.Println(r, entry{"abc"[i:], "abc"[:i]}, []entry{{"abc"[i:], "x"}}, *[]*entry{{val: "abc"[i:]}}[0])
	list := []any{"abc"[i:], 1}
	list[1] = "abc"[:i]
	fmt.Println(append(list, "xyz"[i:]), [3]any{2: "abc"[i:]}, []string{"abc"[i:]})
	keys := map[any]any{"abc"[i:]: "abc"[:i]}
	keys["xyz"[i:]] = 2
	fmt.Println(keys["bc"], keys["wyz"[i:]], len(keys))
	delete(keys, "abc"[i:])
	fmt.Println(keys)

	// Channels, a type of case, a panic, a deferred call and a goroutine.
	ch := make(chan any, 2)
	ch <- "abc"[i:]
	select {
	case ch <- "abc"[:i]:
	default:
	}
	fmt.Println(<-ch, <-ch)
	switch a {
	case "abc"[:i]:
		fmt.Println("case")
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		panic("abc"[i:])
	}()
	func() {
		defer func(s string, a any) { fmt.Println("deferred", s, a) }("abc"[i:], "abc"[:i])
		defer fmt.Println("abc"[i:], 1)
	}()
	done := make(chan bool)
	go func(s string, a any) {
		fmt.Println("goroutine", s, a)
		done <- true
	}("abc"[i:], "abc"[:i])
	<-done

	// Ranges read runes, not bytes.
	for j, c := range "héllo"[i:] {
		fmt.Print(j, ":", string(c), " ")
	}
	for j := range "añb"[i:] {
		fmt.Print(j, " ")
	}
	for range "日本"[:] {
		fmt.Print("rune ")
	}
	fmt.Println()

	// Several values at once, which C# holds in a tuple.
	p, q := "abc"[i:], "abc"[:i]
	p, q = q+"!", "xyz"[i:]
	var u, w = "abc"[i:], "abc"[:i]
	fmt.Println(p, q, u, w)

	// The builtins, a conversion to runes, and an index, whose every value Go checks at run time.
	fmt.Println(min("abc"[i:], "abc"[:i]), max("b"[:i], "abc"[:i], "c"), min("xyz"[i:], p), len("abc"[i:]))
	fmt.Println([]rune("héllo"[i:]), []byte("abc"[i:]), string("abc"[i:]))
	fmt.Println("abc"[i:][i], "abc"[i:][0], "abc"[1:][uint8(i)], ("ab" + "cd")[i+2], ("abc")[i])
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println("abc"[i:][2])
	}()

	// A slice of a slice, and of a concatenation.
	fmt.Println("abcdef"[1:][i:3], ("ab" + "cd")[i:], id("abcdef"[1:][i:]), "abcdef"[1:][:2] == "bc", "abcdef"[1:][:2]+"!")
}

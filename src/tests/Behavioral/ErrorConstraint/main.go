package main

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"

	"ErrorConstraint/lib"
	"ErrorConstraint/lib/mid"
)

type APIError struct{ Msg string }

func (a *APIError) Error() string {
	if a == nil {
		return "nil api error"
	}
	return "api: " + a.Msg
}

func (a *APIError) Unwrap() error { return fs.ErrNotExist }

type Code int

func (c Code) Error() string { return "code " + strconv.Itoa(int(c)) }

type Wrapped struct{ *APIError }

type Emb struct{ error }

func zero[T error]() string {
	var e T
	return e.Error()
}

func parse[T error](set func(*T)) (e T, err error) {
	set(&e)
	return e, e
}

func text[T error](e T) (s string) {
	f := e.Error
	return f() + "|" + fmt.Sprintf("%T", e)
}

func same[T error](e T) bool { return any(e) == any(e) && error(e) == error(e) }

func isNil[T error](e T) bool { return any(e) == nil }

func pick[T error](es map[string]T, k string) T { return es[k] }

func first[T error](es []T) T { return es[0] }

func send[T error](c chan T, e T) string { c <- e; return (<-c).Error() }

func both[A error, B interface {
	error
	Unwrap() error
}](a A, b B) string {
	return a.Error() + b.Error() + b.Unwrap().Error()
}

func rec[T error](n int, e T) string {
	if n == 0 {
		return e.Error()
	}
	return rec(n-1, e) + "."
}

type list[E error] struct {
	e    E
	next *list[E]
}

func (l *list[E]) all() string {
	if l == nil {
		return ""
	}
	return l.e.Error() + ";" + l.next.all()
}

type Handler[E error] interface{ Handle(E) string }

type printer struct{}

func (printer) Handle(e *APIError) string { return "handled " + e.Msg }

func run[E error](h Handler[E], e E) string { return h.Handle(e) + e.Error() }

func deferred[T error](e T) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	panic(e)
}

func main() {
	a := &APIError{"a"}
	fmt.Println(zero[*APIError](), zero[Code](), lib.Zero[*APIError](), lib.Zero[*lib.LibErr](), lib.Zero[Code](), lib.Zero[lib.Plain]())
	e, err := parse(func(p **APIError) { *p = a })
	fmt.Println(e == a, err == error(a), errors.Is(err, fs.ErrNotExist))
	c, err := parse(func(p *Code) { *p = 5 })
	fmt.Println(c, err)
	fmt.Println(text(a), text(Code(2)), text(&Wrapped{a}), text(Wrapped{a}), text(Emb{a}), text(error(a)))
	fmt.Println(same(a), same(Code(1)), isNil(a), isNil[*APIError](nil), isNil[error](nil))
	fmt.Println(pick(map[string]*APIError{"x": a}, "x") == a, pick(map[string]*APIError{"x": a}, "y") == nil, pick(map[string]Code{"x": 3}, "x"))
	es := []*APIError{a, {"b"}}
	fmt.Println(first(es) == a, send(make(chan *APIError, 1), a), both(Code(1), a), rec(3, a))
	fmt.Println((&list[*APIError]{a, &list[*APIError]{es[1], nil}}).all(), (&list[Code]{4, nil}).all())
	fmt.Println(run(Handler[*APIError](printer{}), a), run[*APIError](printer{}, a))
	fmt.Println(deferred(a), deferred(Code(9)))

	fmt.Println(lib.Show(a), lib.Show(Code(7)), lib.Show(&lib.LibErr{N: 1}), lib.Show(lib.Plain{S: "p"}), lib.Show(&fs.PathError{Op: "op", Path: "p", Err: a}), lib.Show(error(a)))
	fmt.Println(lib.Parse[*APIError](""), lib.Parse[*APIError]("x"), lib.Parse[Code]("x"), lib.Parse[*APIError]("x") == nil)
	b := lib.NewBox(a)
	b.Add(es[1])
	fmt.Println(b.Text(), b.Err == es[1], b.Seen[0] == a, lib.NewBox(Code(8)).Text(), lib.NewBox(&lib.LibErr{N: 2}).Text())
	fmt.Printf("%T %T %T\n", b, *b, lib.NewBox(Code(1)))
	p, ok := lib.Collect(map[int]*APIError{1: a}, 1)
	fmt.Println(p.Err == a, p.Key, ok)
	fmt.Println(lib.Join(a, es[1]), "/", lib.Join(es...), "/", lib.Join(Code(1), Code(2)), "/", lib.Join[*APIError]() == nil)
	grown := lib.Fill(es, a)
	fmt.Println(len(grown), es[0] == a, grown[2] == a)
	got, ok := lib.As[*APIError](fmt.Errorf("w: %w", a))
	fmt.Println(got == a, ok)
	fmt.Println(mid.Via(a), mid.Via(Code(6)), mid.Own(), mid.Via(&mid.MidErr{}))
	h := &mid.Holder[*APIError]{}
	fmt.Println(h.Put(a), h.Err == a)
}

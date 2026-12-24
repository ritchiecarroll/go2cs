package main

import "fmt"

// An expression over untyped constants for a parameter of Go's own int, string, rune or a floating type: C# gives `5 << 1`
// its 32-bit int, joined literals its own string, and an expression over a named constant golib's untyped wrapper. None is
// the parameter's type for a method group (CS0123).
const (
	depthLimit = 5
	scaleBy    = 1.5
	letter     = 'r'
	greeting   = "hi"
)

type stack struct{ name string }

type pusher interface {
	push(n int)
	note(s string)
	both(n int, s string)
}

func (s *stack) push(n int)                  { fmt.Printf("%s push %T %d\n", s.name, n, n) }
func (s *stack) note(t string)               { fmt.Printf("%s note %T %s\n", s.name, t, t) }
func (s *stack) both(n int, t string)        { fmt.Println(s.name, "both", n, t) }
func (s *stack) result(n int) (int, error)   { fmt.Println(s.name, "result", n); return n, nil }
func (s *stack) float(f float64)             { fmt.Printf("%s float %T %v\n", s.name, f, f) }
func (s *stack) letter(r rune)               { fmt.Printf("%s letter %T %c\n", s.name, r, r) }
func (s *stack) complex(c complex128)        { fmt.Printf("%s complex %T %v\n", s.name, c, c) }
func (s *stack) wide(n int64, u uint8)       { fmt.Printf("%s wide %T %d %T %d\n", s.name, n, n, u, u) }
func (s *stack) many(first int, rest ...int) { fmt.Println(s.name, "many", first, rest) }
func (s *stack) boxed(v any)                 { fmt.Printf("%s boxed %T %v\n", s.name, v, v) }

type token struct{ s string }

func (t token) push(n int) { fmt.Println(t.s, "token", n) }

type cell[T any] struct{ v T }

func (c *cell[T]) put(v T)    { fmt.Printf("cell %T %v\n", v, v) }
func (c *cell[T]) size(n int) { fmt.Println("size", n) }

func pushAll(s *stack, n int) {
	var p pusher = s
	f, g := s.push, s.note
	defer s.push(5 << 1)
	defer s.push(1 + 2)
	defer s.push(-(4))
	defer s.push(7 / 2)
	defer s.push(1<<40 + 1)
	defer s.push('a' + 1)
	defer s.push(6.0 / 2)
	defer s.push(depthLimit)
	defer s.push(depthLimit + 1)
	defer s.push(n + 1)
	defer s.note("a" + "b")
	defer s.note(greeting + "!")
	defer s.note(("a") + `b` + greeting)
	defer s.note("one")
	defer s.both(1+2, "a"+"b")
	defer s.both(n, "a"+"b")
	defer s.result(depthLimit * 2)
	defer s.float(scaleBy * 2)
	defer s.float(1 + 2)
	defer s.float(-scaleBy)
	defer s.letter(letter + 1)
	defer s.complex(scaleBy + 1)
	defer s.complex(1 + 2i)
	defer s.wide(1<<33+1, 200+55)
	defer s.many(1+2, 3+4, depthLimit+1)
	defer s.boxed(depthLimit + 1)
	defer s.boxed("a" + "b")
	defer p.push(5 << 1)
	defer p.note("a" + "b")
	defer p.both(1+2, "a"+"b")
	defer token{"t"}.push(1 + 2)
	defer (&cell[int]{}).put(1 + 2)
	defer (&cell[string]{}).put("a" + "b")
	defer (&cell[string]{}).size(1 + 2)
	defer f(1 + 2)
	defer g("a" + "b")
	defer (*stack).push(s, 1+2)
}

type sender struct{ c chan string }

func (s sender) number(n int)         { s.c <- fmt.Sprintf("%T %d", n, n) }
func (s sender) text(t string)        { s.c <- t }
func (s *sender) scaled(f float64)    { s.c <- fmt.Sprint(f) }
func (s sender) pair(n int, t string) { s.c <- fmt.Sprint(n, t) }

func basics() {
	pushAll(&stack{"s"}, 7)
	s := sender{make(chan string)}
	go s.number(5 << 1)
	fmt.Println(<-s.c)
	go s.text("a" + "b")
	fmt.Println(<-s.c)
	go s.scaled(scaleBy * 2)
	fmt.Println(<-s.c)
	go s.pair(depthLimit-1, "a"+"b")
	fmt.Println(<-s.c)
}

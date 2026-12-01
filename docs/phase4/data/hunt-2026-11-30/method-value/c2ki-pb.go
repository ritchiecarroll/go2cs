package main

import "fmt"

type lexer struct{ n int }

type stateFn func(*lexer) stateFn

func lexStart(l *lexer) stateFn {
	l.n++
	if l.n < 3 {
		return lexStart
	}
	return nil
}

func main() {
	l := &lexer{}
	var st func(*lexer) stateFn = lexStart
	fmt.Printf("%T\n", st)
	switch any(st).(type) {
	case stateFn:
		fmt.Println("named arm")
	case func(*lexer) stateFn:
		fmt.Println("unnamed arm")
	}
	for st != nil {
		st = st(l)
	}
	fmt.Println(l.n)
}

package main

import "fmt"

type lexer struct{ steps int }

type stateFn func(*lexer) stateFn

func lexStart(l *lexer) stateFn { l.steps++; return lexEnd }
func lexEnd(l *lexer) stateFn   { l.steps += 10; return nil }

func describe(v any) string {
	switch v.(type) {
	case stateFn:
		return "stateFn"
	case func(*lexer) stateFn:
		return "unnamed"
	}
	return "other"
}

func main() {
	l := &lexer{}
	st := lexStart
	fmt.Printf("%T %s\n", st, describe(st))
	var named stateFn = lexStart
	fmt.Printf("%T %s\n", named, describe(named))
	for st != nil {
		st = st(l)
	}
	fmt.Println(l.steps)
}

package main

import (
	"bufio"
	"fmt"
	"os"
)

type Lexer struct {
	pos int
	*bufio.Writer
}

type Parser struct {
	Lexer
	n int
}

func (l *Lexer) Next() { fmt.Fprintf(l, "[%d]", l.pos); l.pos++ }

func direct() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	l := &Lexer{Writer: w}
	l.Next()
	l.Next()
}

func nested() {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	p := Parser{Lexer: Lexer{Writer: w}}
	p.Next()
	p.Lexer.Next()
}

func main() { direct(); fmt.Println(); nested(); fmt.Println() }

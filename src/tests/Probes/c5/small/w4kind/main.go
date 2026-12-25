package main

import (
	"bufio"
	"fmt"
	"os"
)

type Kind uint8

func (k Kind) String() string { return "k" }

type Token struct {
	Kind
	Text string
}

type L struct {
	n int
	*bufio.Writer
}

func (l *L) Next() (t Token) {
	defer func() {
		if t.Kind != 0 {
			fmt.Fprintf(l, "[%v %s]", t.Kind, t.Text)
		}
	}()
	l.n++
	return Token{Kind(l.n), "x"}
}

func main() {
	w := bufio.NewWriter(os.Stdout)
	l := &L{Writer: w}
	l.Next()
	fmt.Println(l.Buffered())
	w.Flush()
	fmt.Println()
}

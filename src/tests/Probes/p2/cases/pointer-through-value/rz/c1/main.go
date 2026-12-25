package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func f[E namer](e E) string {
	es := []E{e, e}
	m := map[string]E{"k": e}
	return e.Name() + fmt.Sprintf(" %v %v %d %T %T %T", len(fmt.Sprint(es)) > 10, len(fmt.Sprint(m)) > 10, len(es), e, es, m)
}

func main() { fmt.Println(f(&plain{"a"})) }

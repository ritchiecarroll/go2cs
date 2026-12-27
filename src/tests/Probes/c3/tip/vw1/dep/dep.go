package dep

import "fmt"

type T struct{ N int }

func (t T) Name() string { return fmt.Sprint("t", t.N) }

type D int

func (d D) Name() string { return fmt.Sprint("d", int(d)) }

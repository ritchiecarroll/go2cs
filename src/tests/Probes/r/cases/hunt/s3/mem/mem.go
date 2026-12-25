package mem

import (
	"fmt"
	"io"
)

type Mem struct{ Text string }

func (m *Mem) Name() string { return "mem" }
func (m *Mem) Hooks() []func(io.Reader) error {
	return []func(io.Reader) error{func(r io.Reader) error { b, e := io.ReadAll(r); fmt.Println(string(b)); return e }}
}

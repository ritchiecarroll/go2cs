package mem

import (
	"io"
	"strings"
)

type Mem struct{ Text string }

func (m *Mem) Name() string                           { return "mem" }
func (m *Mem) Load(fn func(rd io.Reader) error) error { return fn(strings.NewReader(m.Text)) }

package mem

import (
	"io"
	"strings"
)

type Mem struct{ Text string }

func (m *Mem) Name() string { return "mem" }
func (m *Mem) Open() func() (io.Reader, error) {
	return func() (io.Reader, error) { return strings.NewReader(m.Text), nil }
}

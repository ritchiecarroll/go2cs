package mem

import (
	"io"
	"strings"
)

type Mem struct{ Text string }

func (m *Mem) Name() string              { return "mem" }
func (m *Mem) All() map[string]io.Reader { return map[string]io.Reader{"a": strings.NewReader(m.Text)} }

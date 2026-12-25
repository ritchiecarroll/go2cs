package mem

import "os"

type Mem struct{ Text string }

func (m *Mem) Name() string              { return "mem" }
func (m *Mem) Load(rd os.FileInfo) error { println(rd == nil); return nil }

package api

type Memory interface {
	Size() uint32
	only() string
}

type Mem struct{ N uint32 }

func (m Mem) Size() uint32 { return m.N }
func (m Mem) only() string { return "only" }

func Only(m Memory) string { return m.only() }

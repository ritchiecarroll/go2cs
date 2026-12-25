package kinds

type Store interface {
	Get(k string) string
	Put(k, v string) int
	Name() string
}

type Mem struct{ M map[string]string }

func (m *Mem) Get(k string) string { return m.M[k] }
func (m *Mem) Put(k, v string) int { m.M[k] = v; return len(m.M) }
func (m *Mem) Name() string        { return "mem" }

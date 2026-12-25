package kinds

type Store interface {
	Get(k string) string
	Put(k, v string) int
}

type Mem map[string]string

func (m Mem) Get(k string) string { return m[k] }
func (m Mem) Put(k, v string) int { m[k] = v; return len(m) }

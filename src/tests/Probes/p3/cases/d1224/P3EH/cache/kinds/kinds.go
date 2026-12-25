package kinds

type One interface{ Get(k string) string }

type Mem map[string]string

func (m Mem) Get(k string) string { return m[k] }

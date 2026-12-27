package in

type Header struct{ kv []string }

func (h *Header) Set(k, v string) { h.kv = append(h.kv, k+"="+v) }
func (h *Header) Len() int        { return len(h.kv) }
func (h Header) All() []string    { return h.kv }

type Base struct{ N int }

func (b *Base) Inc() int { b.N++; return b.N }

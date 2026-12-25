package in

type Header struct{ kv []string }

func (h *Header) Set(k string) *Header { h.kv = append(h.kv, k); return h }
func (h *Header) Len() int             { return len(h.kv) }
func (h Header) All() []string         { return h.kv }

type T struct{ N int }

func (t *T) Inc() int { t.N++; return t.N }
func (t T) Get() int  { return t.N }

type Z struct{}

func (z *Z) Name() string { return "z" }

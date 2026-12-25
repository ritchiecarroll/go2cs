package in

type Header struct {
	KV []string
	N  int
}

func (h *Header) Set(k string) *Header { h.KV = append(h.KV, k); h.N++; return h }

type Reader interface{ Read() string }

type R struct{ S string }

func (r R) Read() string { return "read " + r.S }

package other

import "fmt"

// T has another package's m.
type T struct{ N int }

func (t T) m() string { return fmt.Sprint("other.T.m ", t.N) }

type hasM interface{ m() string }

func Name(v any) string {
	if x, ok := v.(hasM); ok {
		return x.m()
	}
	return "no"
}

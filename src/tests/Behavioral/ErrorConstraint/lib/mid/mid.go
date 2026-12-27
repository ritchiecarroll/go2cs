package mid

import "ErrorConstraint/lib"

type MidErr struct{ A, B int }

func (m *MidErr) Error() string { return "mid" }

func Via[T error](e T) string { return lib.Show(e) + "/" + lib.NewBox(e).Text() }

func Own() string {
	return lib.Show(&MidErr{}) + lib.Zero[*lib.LibErr]() + lib.NewBox(&MidErr{}).Text()
}

type Holder[E error] struct{ lib.Box[E] }

func (h *Holder[E]) Put(e E) string { h.Add(e); return h.Text() }

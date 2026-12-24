// Package slice has the name of golib's slice type.
package slice

type Encoder []string

func (e *Encoder) Encode(subject string) string { *e = append(*e, subject); return "slice " + subject }

type Func func(string) string

func (f Func) Encode(subject string) string { return f(subject) }

package builtin

type Json struct{ n int }

func (j *Json) Encode(s string) string { j.n++; return "{" + s + "}" }

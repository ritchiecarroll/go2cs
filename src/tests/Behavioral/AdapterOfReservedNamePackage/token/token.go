// Package token has the name of a type of the program that is renamed.
package token

type Encoder struct{ Last string }

func (e *Encoder) Encode(subject string) string { e.Last = subject; return "token " + subject }

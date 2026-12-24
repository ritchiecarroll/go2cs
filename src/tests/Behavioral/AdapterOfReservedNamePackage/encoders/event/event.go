// Package event has the name of a C# keyword.
package event

type Encoder struct{}

func (*Encoder) Encode(subject string) string { return "event " + subject }

type Level int

func (l Level) Encode(subject string) string { return subject + string(rune('0'+l)) }

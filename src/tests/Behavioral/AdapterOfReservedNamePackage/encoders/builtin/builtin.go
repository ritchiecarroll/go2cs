// Package builtin has the name of golib's class of Go built-ins, as github.com/nats-io/nats.go/encoders/builtin does.
package builtin

type Encoder struct{ Count int }

func (e *Encoder) Encode(subject string) string { e.Count++; return "builtin " + subject }

type Plain struct{ Name string }

func (p Plain) Encode(subject string) string { return p.Name + " " + subject }

type Decoder interface {
	Decode(data string) (string, error)
}

type Text string

func (t Text) Decode(data string) (string, error) { return string(t) + data, nil }

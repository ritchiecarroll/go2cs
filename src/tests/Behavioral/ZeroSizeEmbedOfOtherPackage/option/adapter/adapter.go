// Package adapter holds an empty struct that other packages embed for its pointer method, as
// google.golang.org/api/option/internaloption does.
package adapter

type Settings struct{ Applied []string }

type Embeddable struct{}

func (*Embeddable) Apply(s *Settings) { s.Applied = append(s.Applied, "adapter") }

func (Embeddable) Kind() string { return "embeddable" }

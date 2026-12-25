package lib

// Meter's methods take the address of the receiver's field.
type Meter struct{ s string }

func (m *Meter) Decode() string { last = &m.s; return "meter" + *last }
func (m *Meter) String() string { last = &m.s; return "<meter" + *last + ">" }
func (m *Meter) Set(s string)   { last = &m.s; *last = s }

// Held embeds it one level down.
type Held struct{ Meter }

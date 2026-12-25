package lib

type Decoder interface{ Decode() string }

func Is(v any) bool { _, ok := v.(Decoder); return ok }

var last *string

type Box struct{ S string }

func (b *Box) Decode() string { last = &b.S; return "Box" + *last }

type Val struct{ S string }

func (v Val) Decode() string { return "Val" + v.S }

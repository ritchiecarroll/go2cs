package lib

type Decoder interface{ Decode() string }
type d4 struct{}

func (d4) Decode() string { return "far" }

type d3 struct{ d4 }
type d2 struct{ d3 }
type d1 struct{ d2 }
type Far struct{ d1 }

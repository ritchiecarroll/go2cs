package lib

type Decoder interface{ Decode() string }
type d4 struct{ s string }

func (d d4) Decode() string { return "far" }

type d3 struct{ d4 }
type d2 struct{ d3 }
type d1 struct{ d2 }
type Far struct{ d1 }

type e4 struct{}

func (e4) Decode() string { return "far2" }

type e3 struct{ e4 }
type Near struct{ e3 }

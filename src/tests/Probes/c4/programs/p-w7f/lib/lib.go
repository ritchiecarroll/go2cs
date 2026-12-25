package lib

type Decoder interface{ Decode() string }

type a0 struct{ s string }

func (a0) Decode() string { return "far" }

type a1 struct{ a0 }
type a2 struct{ a1 }
type a3 struct{ a2 }

// Far has Decode four fields down.
type Far struct{ a3 }

type b0 struct{ s string }

func (b0) Decode() string { return "near" }

type b1 struct{ b0 }

// Near has Decode two fields down.
type Near struct{ b1 }

// Direct declares it.
type Direct struct{ s string }

func (Direct) Decode() string { return "direct" }

type p0 struct{ s string }

var keep *string

func (p *p0) Decode() string { keep = &p.s; return "pfar" + *keep }

type p1 struct{ p0 }
type p2 struct{ p1 }
type p3 struct{ p2 }

// PFar has a pointer method four fields down.
type PFar struct{ p3 }

type q0 struct{ s string }

func (q *q0) Decode() string { keep = &q.s; return "pnear" + *keep }

type q1 struct{ q0 }

// PNear has a pointer method two fields down.
type PNear struct{ q1 }

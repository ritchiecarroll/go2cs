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

func (p *p0) Decode() string { return "pfar" }

type p1 struct{ p0 }
type p2 struct{ p1 }
type p3 struct{ p2 }

// PFar has a pointer method four fields down.
type PFar struct{ p3 }

type q0 struct{ s string }

func (q *q0) Decode() string { return "pnear" }

type q1 struct{ q0 }

// PNear has a pointer method two fields down.
type PNear struct{ q1 }

type im struct{}

func (im) Decode() string { return "hidden" }

type h1 struct{ Decoder }

// HI has an interface's Decode two levels down.
type HI struct{ h1 }

func NewHI() HI { return HI{h1{im{}}} }

type h2 struct{ h1 }
type h3 struct{ h2 }
type h4 struct{ h3 }

// HFar has it five down.
type HFar struct{ h4 }

func NewHFar() HFar { return HFar{h4{h3{h2{h1{im{}}}}}} }

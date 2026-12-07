package lib

import "SameNameDeepGen/shapes"

// PacketConn is x/net's ipv4/ipv6 shape with nothing of its own: Go selects every method of shapes.PacketConn through
// the field two levels down, so the value implements the interface, and that field is named like this struct.
type rawOpt struct{ hops int }

type payloadHandler struct {
	shapes.PacketConn
	rawOpt
}

type genericOpt struct{ ttl int }

type PacketConn struct {
	genericOpt
	payloadHandler
}

func NewPacketConn(c shapes.PacketConn) *PacketConn {
	return &PacketConn{genericOpt{64}, payloadHandler{c, rawOpt{7}}}
}

// Wrapper promotes a whole interface from below a struct embed, under a name that collides with nothing.
type inner struct{ shapes.Addrer }

type Wrapper struct{ inner }

func NewWrapper(a shapes.Addrer) *Wrapper { return &Wrapper{inner{a}} }

// LocalOf calls the deep-promoted method through a pointer inside the struct's own package.
func LocalOf(w *Wrapper) string { return w.LocalAddr() }

// Dual is the control that could take a form from both sides: its own value Name shadows the interface's, so
// LocalAddr is the converter's method set entry and the value still implements Addrer.
type handler struct{ shapes.Addrer }

type Dual struct{ handler }

func (d Dual) Name() string { return "dual" }

func NewDual(a shapes.Addrer) *Dual { return &Dual{handler{a}} }

// AsAddrer converts the value inside lib, so lib's own compilation records the pair as well.
func AsAddrer(d *Dual) shapes.Addrer { return *d }

// Shallow is the depth-one control.
type Shallow struct{ shapes.Addrer }

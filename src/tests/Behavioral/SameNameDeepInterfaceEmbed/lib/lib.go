// lib carries golang.org/x/net's ipv4/ipv6 shape: a struct named PacketConn that reaches an interface
// field named PacketConn one embed down, so the promoted field collides with the struct's own name.
package lib

import "SameNameDeepInterfaceEmbed/shapes"

type rawOpt struct{ reads int }

type payloadHandler struct {
	shapes.PacketConn
	rawOpt
}

func (c *payloadHandler) ok() bool { return c != nil && c.PacketConn != nil }

type genericOpt struct{ ttl int }

func (o *genericOpt) TTL() int { return o.ttl }

// PacketConn's LocalAddr and ReadFrom are promoted from the shapes.PacketConn two levels down.
type PacketConn struct {
	genericOpt
	payloadHandler
}

func NewPacketConn(c shapes.PacketConn) *PacketConn {
	return &PacketConn{genericOpt{64}, payloadHandler{PacketConn: c}}
}

// Close is PacketConn's own, on the pointer, as x/net's is: the VALUE then lacks Close, does not implement
// shapes.PacketConn on its own, and its promoted LocalAddr and ReadFrom are the converter's method-set entries.
func (c *PacketConn) Close() error {
	if !c.payloadHandler.ok() {
		return nil
	}
	return c.payloadHandler.PacketConn.Close()
}

// Network reaches the field explicitly, as x/net's endpoint methods do.
func (c *PacketConn) Network() string {
	if !c.payloadHandler.ok() {
		return "invalid"
	}
	return c.payloadHandler.PacketConn.LocalAddr()
}

// Control: depth 1, a dual embed, the interface field named like the struct. Its rename was already in
// place, so it reads the same before and after.
type Extra struct{ tag string }

func (e *Extra) Tag() string { return e.tag }

type Conn struct {
	shapes.Conn
	*Extra
}

func NewConn(c shapes.Conn) *Conn { return &Conn{c, &Extra{"dual"}} }

// Control: deep, but the interface field's name differs from the outer struct's.
type inner struct{ shapes.PacketConn }

type Wrapper struct{ inner }

func NewWrapper(c shapes.PacketConn) *Wrapper { return &Wrapper{inner{c}} }

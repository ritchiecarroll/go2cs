// shapes supplies net.PacketConn- and net.Conn-shaped interfaces, and in-memory values for them, for the
// deep same-name interface-embed guard. The collision is only expressible across packages: one package
// cannot declare a struct and an interface of the same name.
package shapes

type PacketConn interface {
	LocalAddr() string
	ReadFrom(b []byte) (int, string, error)
	Close() error
}

type Conn interface {
	LocalAddr() string
	RemoteAddr() string
	Close() error
}

type memPacketConn struct {
	addr   string
	closed bool
}

func (c *memPacketConn) LocalAddr() string { return "udp:" + c.addr }

func (c *memPacketConn) ReadFrom(b []byte) (int, string, error) {
	return copy(b, "payload"), "peer:" + c.addr, nil
}

func (c *memPacketConn) Close() error {
	c.closed = true
	return nil
}

func NewPacketConn(addr string) PacketConn { return &memPacketConn{addr: addr} }

type memConn struct{ local, remote string }

func (c memConn) LocalAddr() string  { return "tcp:" + c.local }
func (c memConn) RemoteAddr() string { return "tcp:" + c.remote }
func (c memConn) Close() error       { return nil }

func NewConn(local, remote string) Conn { return memConn{local, remote} }

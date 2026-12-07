package shapes

// PacketConn shares its name with the struct that embeds it two levels down in lib, as net.PacketConn does in
// golang.org/x/net/ipv4 and ipv6.
type PacketConn interface {
	LocalAddr() string
	Network() string
}

type fakePacket struct{ addr string }

func (f *fakePacket) LocalAddr() string { return "udp:" + f.addr }
func (f *fakePacket) Network() string   { return "udp" }

func NewPacketConn(addr string) PacketConn { return &fakePacket{addr} }

type Addrer interface {
	LocalAddr() string
	Name() string
}

type mem struct{ a string }

func (m *mem) LocalAddr() string { return "mem:" + m.a }
func (m *mem) Name() string      { return "name:" + m.a }

func NewAddrer(a string) Addrer { return &mem{a} }

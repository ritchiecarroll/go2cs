// shapes supplies a net.Conn-shaped interface for the same-name interface-embed guard. The collision is
// only expressible across packages: one package cannot declare a struct and an interface of the same name.
package shapes

import "errors"

// ErrClosed is returned by a Pipe used after Close.
var ErrClosed = errors.New("shapes: use of closed connection")

// Conn has net.Conn's shape, with string addresses.
type Conn interface {
	Read(b []byte) (n int, err error)
	Write(b []byte) (n int, err error)
	Close() error
	LocalAddr() string
	RemoteAddr() string
}

// Pipe is a loopback Conn: Write appends to a buffer that Read drains.
type Pipe struct {
	Name   string
	buf    []byte
	closed bool
}

func NewPipe(name string) *Pipe {
	return &Pipe{Name: name}
}

func (p *Pipe) Read(b []byte) (int, error) {
	if p.closed {
		return 0, ErrClosed
	}

	n := copy(b, p.buf)
	p.buf = p.buf[n:]
	return n, nil
}

func (p *Pipe) Write(b []byte) (int, error) {
	if p.closed {
		return 0, ErrClosed
	}

	p.buf = append(p.buf, b...)
	return len(b), nil
}

func (p *Pipe) Close() error {
	if p.closed {
		return ErrClosed
	}

	p.closed = true
	return nil
}

func (p *Pipe) LocalAddr() string { return "local:" + p.Name }

func (p *Pipe) RemoteAddr() string { return "remote:" + p.Name }

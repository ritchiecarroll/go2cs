package dns

import (
	"errors"
	"net"
	"time"
)

type Conn struct {
	net.Conn
	UDPSize uint16
}

type Transfer struct {
	*Conn
	DialTimeout time.Duration
}

type fake struct {
	net.Conn
	closed int
}

func (f *fake) Close() error                      { f.closed++; return errors.New("closed") }
func (f *fake) SetReadDeadline(t time.Time) error { return nil }
func (f *fake) Read(p []byte) (int, error)        { return copy(p, "dns"), nil }

func New() *Transfer { return &Transfer{Conn: &Conn{Conn: &fake{}, UDPSize: 3}} }

func (t *Transfer) In() (error, error) {
	defer t.Close()
	err := t.SetReadDeadline(time.Now())
	return err, t.Close()
}

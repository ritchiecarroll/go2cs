// Package c7 is one shape.
package c7

import (
	"fmt"
	"net"
	"time"
)

type Conn struct {
	net.Conn
	UDPSize uint16
}
type Transfer struct {
	*Conn
	ReadTimeout time.Duration
}

func (t *Transfer) run() (s string) {
	defer t.Close()
	if err := t.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		return err.Error()
	}
	b := make([]byte, 3)
	n, err := t.Read(b)
	return fmt.Sprint(n, err, string(b), t.RemoteAddr().Network())
}
func Run() string {
	a, z := net.Pipe()
	go z.Write([]byte("abc"))
	t := &Transfer{Conn: &Conn{Conn: a}}
	s := t.run()
	var c net.Conn = t
	_, err := c.Write([]byte("x"))
	_, ok := any(t).(net.Conn)
	return fmt.Sprint(s, err, ok)
}

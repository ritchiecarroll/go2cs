// Package a listens on a unix socket.
package a

import "net"

// Listen makes the socket and leaves its file behind when the listener closes.
func Listen(name string) error {
	ln, err := net.Listen("unix", name)
	if err != nil {
		return err
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	return ln.Close()
}

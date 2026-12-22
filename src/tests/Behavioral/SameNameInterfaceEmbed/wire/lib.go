// wire supplies a second interface named Conn, with syscall.Conn's shape, for the struct that embeds two of one name.
package wire

type Conn interface {
	Handle() int
}

// Fixed is a Conn with a fixed handle.
type Fixed int

func (f Fixed) Handle() int { return int(f) }

package lib

type Conn interface {
	Send(s string) string
	Close() error
}

type Reader interface {
	Read(p []byte) (int, error)
	Peek() string
}

type Getter[T any] interface{ Get() T }

type Wire string

func (w Wire) Send(s string) string { return "wire " + string(w) + s }
func (w Wire) Close() error         { return nil }

type Peeker string

func (p Peeker) Read(b []byte) (int, error) { return copy(b, p), nil }
func (p Peeker) Peek() string               { return "peek " + string(p) }

type Int int

func (i Int) Get() int { return int(i) }

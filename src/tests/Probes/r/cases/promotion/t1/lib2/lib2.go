package lib2

import "t1/lib"

type Conn interface{ Handle() int }

type Reader interface{ Lines() int }

type H int

func (h H) Handle() int { return int(h) }
func (h H) Lines() int  { return int(h) * 2 }

type other = Conn

// Both is a library's own struct over two interfaces of one name.
type Both struct {
	lib.Conn
	other
}

func MakeBoth(c lib.Conn, h int) *Both { return &Both{c, H(h)} }

type Named interface{ Name() string }

type Getter interface{ Fetch() string }

type F string

func (f F) Fetch() string { return "fetch " + string(f) }

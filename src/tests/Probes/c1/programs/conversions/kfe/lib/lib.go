package lib

import "kfe/third"

type Key struct {
	Code int
	Text string
}

func (k Key) String() string { return "Key " + k.Text }

type Press Key

func (p Press) String() string { return "press " + p.Text }

type Release Key

func (r Release) String() string { return "release " + r.Text }

type Long Release

func (r Long) String() string { return "long " + r.Text }

type file struct {
	Name string
	Data []byte
}
type File file
type Part file

func (p Part) String() string { return "part " + p.Name + string(p.Data) }

type A third.Base
type B third.Base

func (b B) First() int { return b.Cells[0] }

func Next() Press { calls++; return Press{calls, "next"} }

var calls int

func Calls() int { return calls }

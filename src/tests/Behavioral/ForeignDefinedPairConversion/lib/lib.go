package lib

import "ForeignDefinedPairConversion/third"

type Key struct {
	Code int
	Text string
}

func (k Key) String() string { return "key " + k.Text }

// Press and Release are defined over Key, Long over Release.
type Press Key

func (p Press) String() string { return "press " + p.Text }

type Release Key

func (r Release) String() string { return "release " + r.Text }

type Long Release

func (l Long) String() string { return "long " + l.Text }

// A and B are defined over another package's type.
type A third.Base

type B third.Base

func (b B) First() int { return b.Cells[0] }

func (b B) Note() string { return third.Base(b).Note() }

var calls int

func Next() Press {
	calls++
	return Press{Code: calls, Text: "next"}
}

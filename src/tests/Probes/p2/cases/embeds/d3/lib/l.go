package lib

import "example.com/probe/base"

type Box struct{ base.Pair }

func NewBox(n string) Box { return Box{base.Impl{n}} }

type conn struct{ base.Stream }

type Conn struct{ *conn }

type stream struct{}

func (stream) Send(p base.Packet, more ...base.Packet) (int, error) { return len(p.B) + len(more), nil }
func (stream) Name() string                                         { return "stream" }

func NewConn() Conn { return Conn{&conn{stream{}}} }

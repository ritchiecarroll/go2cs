// Package gelf wraps another package of its name.
package gelf

import "example/same/dep/gelf"

const name = "gelf"

const Level = gelf.Level

const Uncompressed = gelf.Uncompressed

type Mode = gelf.Mode

type Options struct {
	N int
	W gelf.Writer
}

func (o *Options) to() *gelf.Options { return &gelf.Options{N: o.N} }

type logger struct {
	writer gelf.Writer
	opts   *gelf.Options
}

func New(addr string) (*logger, error) {
	w, err := gelf.NewTCPWriter(addr)
	if err != nil {
		return nil, err
	}
	w.Addr += "!"
	return &logger{writer: w, opts: (&Options{N: 3}).to()}, nil
}

func (l *logger) Log(s string) int {
	if _, ok := l.writer.(*gelf.TCPWriter); ok {
		return l.writer.Write(name+s) + l.opts.N + gelf.Level
	}
	return 0
}

var Default gelf.Writer = gelf.Default

func NewTCPWriter(addr string) (*gelf.TCPWriter, error) { return gelf.NewTCPWriter("own " + addr) }

func Pack(v int) []int { return gelf.Pack(v) }

func Modes(m gelf.Mode) (Mode, map[string]gelf.Mode) { return m + 1, map[string]gelf.Mode{"a": m} }

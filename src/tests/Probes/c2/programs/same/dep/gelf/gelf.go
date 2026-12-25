package gelf

import "fmt"

type Writer interface{ Write(s string) int }

type TCPWriter struct{ Addr string }

func (w *TCPWriter) Write(s string) int { fmt.Println(w.Addr, s); return len(s) }

func NewTCPWriter(addr string) (*TCPWriter, error) { return &TCPWriter{addr}, nil }

const Level = 7

var Default = &TCPWriter{"default"}

type Options struct{ N int }

type Mode int

const Uncompressed Mode = 0

func Pack[T any](v T) []T { return []T{v} }

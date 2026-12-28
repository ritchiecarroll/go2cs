package lib

import "fmt"

type closer interface {
	Close() error
	Say(s string) string
}
type c struct{ s string }

func (c c) Close() error        { fmt.Println("close", c.s); return nil }
func (c c) Say(s string) string { fmt.Println("say", c.s, s); return c.s + s }

type hold struct{ closer }
type H struct{ hold }
type PH struct{ *hold }
type D struct{ closer }

func NewH(s string) H     { return H{hold{c{s}}} }
func NewPH(s string) PH   { return PH{&hold{c{s}}} }
func NewD(s string) *D    { return &D{c{s}} }
func (h *H) Set(s string) { h.hold.closer = c{s} }
func (h PH) Set(s string) { h.hold.closer = c{s} }
func (h *D) Set(s string) { h.closer = c{s} }

type Say struct{ closer }

func NewSay(s string) *Say  { return &Say{c{s}} }
func (h *Say) Set(s string) { h.closer = c{s} }

package liba

import (
	"P3PB/libb"
	"P3PB/libc"
)

// Far's Name is an accessor of libb's accessor: two levels down.
type Far struct{ libb.Mid }

type PFar struct{ libb.PMid }

type DFar struct{ libb.DMid }

// Mix holds Tag at one level (Flat) and at two (Mid's Args).
type Mix struct {
	libc.Flat
	libb.Mid
}

func NewPFar(name string) PFar { return PFar{libb.PMid{Args: &libc.Args{Name: name}}} }

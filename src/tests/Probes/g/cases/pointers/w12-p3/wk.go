package main

import "unsafe"

type words2 [4]uint16

type P2 unsafe.Pointer

func bpWork(bp BP) []byte {
	var a *[8]byte = bp
	return a[1:3:6]
}

func namedWork(p P2, n int) []byte { return (*[8]byte)(unsafe.Pointer(p))[:n] }

func openWork(p P2) []uint16 { return (*[4]uint16)(p)[:] }

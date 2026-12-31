package main

import (
	"fmt"
	"math"
)

const tenth = 0.1
const six = 6

type wide complex128
type narrow complex64

func bits(name string, z complex128) {
	fmt.Printf("%s %x %x\n", name, math.Float64bits(real(z)), math.Float64bits(imag(z)))
}

func bits64(name string, z complex64) {
	fmt.Printf("%s %x %x\n", name, math.Float32bits(real(z)), math.Float32bits(imag(z)))
}

// The parts of a complex constant written in place: Go computes each exactly and rounds it once.
func writtenParts() {
	bits("sum", complex(0.1+0.2, 1-.999))
	bits("bits", complex(0.1*(6&^2), 0.1*(6|1)))
	bits("bit integers", complex(6&^2, 6|1))
	bits("wide integers", complex((1<<24+1)<<0, (1<<24+1)|2))
	bits("complement", complex(^0x1FFFFFF, ^0x1FFFFFF))
	bits("one wide integer", complex((1<<24+1)<<0, 0))
	bits("shift 40", complex(1<<40+1, 1<<40+1))
	bits("shift 63", complex(1<<63, 1<<63))
	bits("small integers", complex(1<<3, 7/2))
	bits("zeros", complex(0.0*-(1<<3), 0.0*-8))
	bits("negated", complex(-(0.1+0.2), +(0.1+0.2)))
	bits("negated zero", complex(-(0.0*8), -0.0))
	bits("exact", complex(1.5*2, 0.5+(1<<2)))
	bits("named", complex(tenth*3, tenth+0.2))
	bits("named exact", complex(tenth*2, math.Pi/2))
	bits("named integer", complex(tenth*six, six*0.7))
	bits("calls", complex(min(0.1+0.2, 5), real(0.1+0.2i)*3))
	bits("nested", complex(real(complex(0.1+0.2, 0)), 0))
	bits("rune", complex('a'*0.1, 'a'+1))
	bits("part of an operation", 2*complex(0.1+0.2, 1-.999)+1i)

	var x float64 = 3
	bits("beside a variable", complex(0.1+0.2, x))
	var a complex64 = complex(0.1*8*0.3, 0)
	bits64("complex64", a)
	var b complex64 = complex((1<<24+1)<<0, 0.1*(6|1))
	bits64("complex64 integers", b)
	var c complex64 = complex(tenth*3, 1.0/(1<<24)+1)
	bits64("complex64 named", c)
	bits64("complex64 conversion", complex64(complex(0.1*8*0.3, tenth*8*0.3)))
	var w wide = complex(0.1+0.2, (1<<24+1)|2)
	bits("defined", complex128(w))
	var wn wide = complex(math.MaxFloat32*2, math.MaxFloat32*2)
	bits("defined named", complex128(wn))
	var n narrow = complex(0.1*8*0.3, tenth*3)
	bits64("defined narrow", complex64(n))
	z := complex(0.1+0.2, 0.0*-8)
	bits("short", z)
	fmt.Println(real(complex(0.1+0.2, 0)) == 0.3, complex(0.1+0.2, 0) == 0.3, any(complex(0.1+0.2, 1)))
	fmt.Println([]complex128{complex(0.1+0.2, 0)}, map[string]complex64{"k": complex(0.1*8*0.3, 1)})
}

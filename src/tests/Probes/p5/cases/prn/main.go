package main

import (
	"example.com/prn/uappend"
	"example.com/prn/uarray"
	"example.com/prn/ubool"
	"example.com/prn/ubuiltin"
	"example.com/prn/ubyte"
	"example.com/prn/uchannel"
	"example.com/prn/ucomplex128"
	"example.com/prn/uerror"
	"example.com/prn/uint"
	"example.com/prn/ulen"
	"example.com/prn/unil"
	"example.com/prn/uobject"
	"example.com/prn/urune"
	"example.com/prn/uslice"
	"example.com/prn/usstring"
	"example.com/prn/ustring"
	"example.com/prn/uuint16"
	"example.com/prn/uuint8"
	"example.com/prn/uuintptr"
)

func main() {
	uerror.Do([]byte("x"), 'r', nil)
	uslice.Do([]byte("x"), 'r', nil)
	uarray.Do([]byte("x"), 'r', nil)
	uchannel.Do([]byte("x"), 'r', nil)
	urune.Do([]byte("x"), 'r', nil)
	ubyte.Do([]byte("x"), 'r', nil)
	uuint8.Do([]byte("x"), 'r', nil)
	ustring.Do([]byte("x"), 'r', nil)
	uuint16.Do([]byte("x"), 'r', nil)
	uint.Do([]byte("x"), 'r', nil)
	uuintptr.Do([]byte("x"), 'r', nil)
	ucomplex128.Do([]byte("x"), 'r', nil)
	unil.Do([]byte("x"), 'r', nil)
	ulen.Do([]byte("x"), 'r', nil)
	uappend.Do([]byte("x"), 'r', nil)
	ubuiltin.Do([]byte("x"), 'r', nil)
	uobject.Do([]byte("x"), 'r', nil)
	usstring.Do([]byte("x"), 'r', nil)
	ubool.Do([]byte("x"), 'r', nil)
}

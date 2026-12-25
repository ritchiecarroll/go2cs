// A second package with the same names, and conversions of its own.
package mid

import "fn4/lib"

type Key struct {
	Code int
	Text string
}

func (k Key) Who() string { return "mid.Key" }

type Num int

type Stamp lib.Key

func (s Stamp) Who() string { return "mid.Stamp" }

func ToLib(k Key) lib.Key         { return lib.Key(k) }
func FromLib(k lib.Key) Key       { return Key(k) }
func NumToLib(n Num) lib.Num      { return lib.Num(n) }
func Wheel(m lib.Mouse) lib.Wheel { return lib.Wheel(m) }

// A type defined over another package's struct, and a struct of this package with the same fields under another name.
package mid

import "fn2/lib"

type MKey struct {
	Code int
	Text string
}

type Stamp lib.Key

func (s Stamp) Who() string { return "mid.Stamp" }

func ToStamp(k MKey) Stamp    { return Stamp(k) }
func FromStamp(s Stamp) MKey  { return MKey(s) }
func StampOf(k lib.Key) Stamp { return Stamp(k) }
func KeyOf(s Stamp) lib.Key   { return lib.Key(s) }

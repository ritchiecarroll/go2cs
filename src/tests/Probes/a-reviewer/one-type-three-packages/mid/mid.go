package mid

import (
	"net/netip"
	"time"

	"genx/lib"
)

type Level int

func (l Level) String() string { return [...]string{"low", "mid", "high"}[l%3] }

func DurBox(d time.Duration) lib.Named[time.Duration]      { return lib.Make(d) }
func DurLabel(b lib.Named[time.Duration]) string           { return b.Label() }
func AnyDur(d time.Duration) any                           { return lib.Make(d) }
func IsDurBox(x any) bool                                  { _, ok := x.(lib.Named[time.Duration]); return ok }
func PtrBox(d time.Duration) *lib.Named[time.Duration]     { b := lib.Make(d); return &b }
func ShowAll(ds []time.Duration) string                    { return lib.Join(ds) }
func LevelBox(l Level) lib.Named[Level]                    { return lib.Make(l) }
func AddrBox(a netip.Addr) lib.Named[netip.Addr]           { return lib.Make(a) }
func Apply(f func(lib.Named[time.Duration]) string) string { return f(lib.Make(7 * time.Second)) }
func Labeled(d time.Duration) lib.Labeled                  { return lib.Make(d) }
func DurList(ds ...time.Duration) lib.List[time.Duration]  { return lib.List[time.Duration](ds) }
func NewStack() *lib.Stack[time.Duration]                  { return &lib.Stack[time.Duration]{} }
func PushTwo(s *lib.Stack[time.Duration])                  { s.Push(time.Hour); s.Push(2 * time.Hour) }
func Describe(x any) string {
	switch v := x.(type) {
	case lib.Named[time.Duration]:
		return "named duration " + v.Label()
	case *lib.Named[time.Duration]:
		return "pointer to named duration " + v.Label()
	case lib.Named[Level]:
		return "named level " + v.Label()
	case lib.List[time.Duration]:
		return "list " + v.String()
	case lib.Stringer:
		return "stringer " + v.String()
	}
	return "other"
}

var ShowDur = lib.Show[time.Duration]
var ShowLevel = lib.Show[Level]

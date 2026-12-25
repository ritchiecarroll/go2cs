// Package mid makes the same instantiations as the program, and passes them on.
package mid

import (
	"fmt"
	"time"

	"go2cs/P3V1/lib"
)

type Level int

func (l Level) String() string { return fmt.Sprint("L", int(l)) }

func Box() lib.Box[time.Duration]   { return lib.Wrap(time.Second) }
func BoxAny() any                   { return lib.Box[time.Duration]{V: time.Second} }
func WrapAny() any                  { return lib.WrapAny(time.Second) }
func Set() *lib.Set[time.Duration]  { return lib.NewSet(time.Second) }
func SetAny() any                   { return lib.NewSet(time.Second, time.Minute) }
func LevelBox() lib.Box[Level]      { return lib.Wrap(Level(1)) }
func LevelBoxAny() any              { return lib.WrapAny(Level(1)) }
func Key() any                      { return lib.Key(time.Second) }
func LevelKey() any                 { return lib.Key(Level(1)) }
func Slice() []time.Duration        { return lib.Slice(time.Second, time.Minute) }
func SliceAny() any                 { return lib.Slice(time.Second) }
func Store()                        { lib.Store(time.Minute) }
func Keep() int                     { return lib.Keep(time.Minute) + lib.Keep(Level(3)) }
func Map() map[time.Duration]string { return lib.Map(time.Second) }
func MapAny() any                   { return lib.Map(time.Second) }
func Fn() any                       { return lib.Fn(time.Second) }
func Ptr() *time.Duration           { return lib.Ptr(time.Second) }

func Generic[S fmt.Stringer](x S) any           { return lib.WrapAny(x) }
func GenericBox[S fmt.Stringer](x S) lib.Box[S] { return lib.Wrap(x) }
func GenericKey[K lib.Keyed](k K) any           { return lib.Key(k) }

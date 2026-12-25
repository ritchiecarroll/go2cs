// Review probe: more ways a generic of another package reads its value through package unsafe, two type parameters,
// and a library between the program and the generic.
package main

import (
	"fmt"
	"io/fs"
	"math/big"
	"reflect"
	"time"

	"go2cs/P3X2/lib"
	"go2cs/P3X2/hub"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type ptr struct{ n int64 }

func (p *ptr) String() string { return fmt.Sprint("ptr", p.n) }

func main() {
	d := 3 * time.Second
	m := time.March
	k := reflect.Struct
	fm := fs.ModeDir
	acc := big.Above
	fmt.Println("01", lib.Size(d), lib.Size(fm), lib.Size(acc), lib.Size(k), lib.Size(&ptr{4}), lib.Size[fmt.Stringer](d), lib.Size(fmt.Stringer(m)))
	fmt.Println("02", lib.KeySize(d, d), lib.KeySize(m, time.April), lib.KeySize(own(1), own(1)), lib.KeySize(acc, big.Below))
	fmt.Println("03", lib.Pair(d, m), lib.Pair(m, d), lib.Pair(own(2), d), lib.Pair(d, own(3)), lib.Pair(acc, fm))
	fmt.Println("04", lib.Bytes(d), lib.Bytes(own(258)), lib.Bytes(acc), lib.Bytes(fm))
	fmt.Println("05", lib.View(d), lib.View(acc), lib.View(own(7)))
	fmt.Println("06", lib.Deref(d), lib.Deref(fm), lib.Deref(own(8)))
	fmt.Println("08", lib.Addr(d), lib.Addr(own(9)))
	fmt.Println("09", lib.Go(d), lib.Go(acc), lib.Go(own(10)))
	fmt.Println("10", hub.Size(d), hub.Size(own(11)), hub.Size(acc))
	fmt.Println("11", hub.Shown(d), hub.Shown(own(12)), hub.Shown(m))
	fmt.Println("12", hub.Pair(d, m), hub.Pair(own(13), acc))
	fmt.Println("13", hub.Second())
	fmt.Println("14", hub.KeySize(d, d), hub.KeySize(own(1), own(2)))
}

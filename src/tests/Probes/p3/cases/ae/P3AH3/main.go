package main

import (
	"fmt"
	"time"
)

const c = 3

type Ints []int
type Bytes []byte
type Ds []time.Duration
type Mons []time.Month
type IDs []ID
type ID int
type holder struct{ is Ints }

func main() {
	var bs Bytes
	bs = append(bs, 'a'+1, 1+2, c, 0xff)
	fmt.Println(bs)
	var ds Ds
	ds = append(ds, 5, time.Second, 2*time.Millisecond, c, 1+2)
	fmt.Println(ds)
	var mo Mons
	mo = append(mo, 1, time.March, c+1)
	fmt.Println(mo)
	h := holder{}
	h.is = append(h.is, 1+1, c)
	fmt.Println(h)
	var ids IDs
	ids = append(ids, 1, 2+3, ID(4), 'a')
	fmt.Println(ids)
	fmt.Printf("%T %T %T\n", bs, ds, ids)
}

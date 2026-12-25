package main

import (
	"fmt"

	"P3PB/liba"
	"P3PB/libb"
	"P3PB/mid"
)

type inner struct{ Name string }
type near struct{ inner }

// 1. Three packages deep: liba.Far's Name at three, near's at two.
type both struct {
	liba.Far
	near
}

// 2. One level less in the library: libb.Mid's Name at two, near's at two is a tie Go refuses, so near1 at one.
type near1 struct{ Name string }
type midNear1 struct {
	libb.Mid
	near1
}

// 3. libb.Mid's Name at two, the program's at three.
type i1 struct{ Name string }
type i2 struct{ i1 }
type n3 struct{ i2 }
type midDeep struct {
	libb.Mid
	n3
}

// 4. liba.Far's Name at three, the program's at three is a tie; the program's at four.
type n4 struct{ n3 }
type farDeeper struct {
	liba.Far
	n4
}

// 5. Through pointers in two libraries.
type pfar struct {
	liba.PFar
	near
}

// 6. A defined type two libraries down.
type dfar struct {
	liba.DFar
	near
}

// 7. liba.Mix: Tag at two through Flat, at three through Mid; the program's at three.
type t1 struct{ Tag string }
type t2 struct{ t1 }
type t3 struct{ t2 }
type mixDeep struct {
	liba.Mix
	t3
}

// 8. Another package's struct that itself picked Near's Name; here its Name is at three (Both, Near, Inner).
type overMid struct {
	mid.Both
	n4
}
type overMidNear struct {
	mid.Both
	near
}

func main() {
	var b both
	b.Far.Name, b.near.Name = "far", "near"
	b.Name += " w"
	p := &b.Name
	*p += "!"
	fmt.Println("1", b.Name, b.Far.Name, b.near.Name, b.Who(), b.Tag == "")

	var m midNear1
	m.Mid.Name, m.near1.Name = "mid", "near1"
	m.Name += " w"
	fmt.Println("2", m.Name, m.Mid.Name, m.near1.Name)

	var md midDeep
	md.Mid.Name, md.n3.Name = "mid", "own3"
	md.Name += " w"
	fmt.Println("3", md.Name, md.Mid.Name, md.n3.Name)

	var fd farDeeper
	fd.Far.Name, fd.n4.Name = "far", "own4"
	fd.Name += " w"
	fmt.Println("4", fd.Name, fd.Far.Name, fd.n4.Name)

	pf := pfar{PFar: liba.NewPFar("pfar")}
	pf.near.Name = "pnear"
	pf.Name += " w"
	fmt.Println("5", pf.Name, pf.PFar.Name, pf.near.Name)

	var df dfar
	df.DFar.Name, df.near.Name = "dfar", "dnear"
	df.Name += " w"
	fmt.Println("6", df.Name, df.DFar.Name, df.near.Name)

	var mx mixDeep
	mx.Flat.Tag, mx.Mid.Tag, mx.t3.Tag = "flat", "midtag", "own"
	mx.Tag += " w"
	fmt.Println("7", mx.Tag, mx.Flat.Tag, mx.Mid.Tag, mx.t3.Tag, mx.Mix.Tag)

	var om overMid
	om.Both.Far.Name, om.Both.Near.Name, om.n4.Name = "far", "midnear", "own4"
	om.Name += " w"
	fmt.Println("8", om.Name, om.Both.Name, om.Both.Far.Name, om.n4.Name, om.Which())

	var on overMidNear
	on.Both.Far.Name, on.Both.Near.Name, on.near.Name = "far", "midnear", "near"
	on.Name += " w"
	fmt.Println("8", on.Name, on.Both.Name, on.near.Name, on.Which())
}

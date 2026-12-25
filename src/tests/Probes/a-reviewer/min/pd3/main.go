package main

import (
	"fmt"

	"pd3/lib"
)

type ownBase struct{ Name string }
type ownDef ownBase
type ownLow struct{ Name string }

type deep struct{ ownLow }
type deepLib struct{ lib.Low }
type deepPtr struct{ *lib.Low }

type a struct { // lib's defined type one level down, this package's field two levels down
	deep
	lib.Def
}

type b struct { // the same with this package's defined type
	deep
	ownDef
}

type c struct { // lib's defined type beside lib's deeper struct
	deepLib
	lib.Def
}

type d struct { // the deeper one behind a pointer embed
	deepPtr
	lib.Def
}

type e struct { // lib's plain struct in the same place, for comparison
	deep
	lib.Base
}

func main() {
	{
		v := a{}
		q := &v
		q.Name = "w"
		fmt.Println("a through a pointer:", "low="+v.deep.Name, "def="+v.Def.Name, "read="+q.Name)
		v.Name = "x"
		fmt.Println("a by value:", "low="+v.deep.Name, "def="+v.Def.Name, "read="+v.Name)
	}
	{
		v := b{}
		q := &v
		q.Name = "w"
		fmt.Println("b through a pointer:", "low="+v.deep.Name, "def="+v.ownDef.Name, "read="+q.Name)
	}
	{
		v := c{}
		q := &v
		q.Name = "w"
		fmt.Println("c through a pointer:", "low="+v.deepLib.Name, "def="+v.Def.Name, "read="+q.Name)
	}
	{
		v := d{deepPtr: deepPtr{&lib.Low{}}}
		q := &v
		q.Name = "w"
		fmt.Println("d through a pointer:", "low="+v.deepPtr.Name, "def="+v.Def.Name, "read="+q.Name)
	}
	{
		v := e{}
		q := &v
		q.Name = "w"
		fmt.Println("e through a pointer:", "low="+v.deep.Name, "base="+v.Base.Name, "read="+q.Name)
	}
}

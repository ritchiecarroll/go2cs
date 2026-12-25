package main

import (
	"fmt"

	"pd5/lib"
)

type low struct{ id int }
type mid struct{ low }
type far struct{ mid }

type a struct { // lib's id behind lib's unexported embed, one level below Holder
	far
	lib.Holder
}

type b struct { // lib's id two levels below Deep
	far
	lib.Deep
}

type c struct { // lib's id as Plain's own field
	far
	lib.Plain
}

type d struct { // a defined type over lib's struct with the unexported embed
	far
	lib.DefHolder
}

func main() {
	{
		v := a{far{mid{low{7}}}, lib.NewHolder(1)}
		fmt.Println("a read", v.id)
		v.id = 70
		fmt.Println("a write", v.far.mid.low.id, v.Holder.Get())
		q := &v
		q.id = 71
		fmt.Println("a pointer", v.far.mid.low.id, v.Holder.Get())
	}
	{
		v := b{far{mid{low{8}}}, lib.NewDeep(2)}
		fmt.Println("b read", v.id)
		v.id = 80
		fmt.Println("b write", v.far.mid.low.id, v.Deep.Get())
	}
	{
		v := c{far{mid{low{9}}}, lib.NewPlain(3)}
		fmt.Println("c read", v.id)
		v.id = 90
		fmt.Println("c write", v.far.mid.low.id, v.Plain.Get())
	}
	{
		v := d{far{mid{low{6}}}, lib.NewDefHolder(4)}
		fmt.Println("d read", v.id)
		v.id = 60
		fmt.Println("d write", v.far.mid.low.id, lib.GetDef(v.DefHolder))
	}
}

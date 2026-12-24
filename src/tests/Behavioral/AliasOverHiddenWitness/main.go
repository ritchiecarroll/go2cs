package main

import (
	"fmt"

	"AliasOverHiddenWitness/lib"
)

type command struct {
	flags []lib.Flag
	level *lib.IntFlag
	name  lib.StringFlag
}

// Tag is an alias of this package over the library's.
type Tag = lib.StringSliceFlag

func set(f lib.Flag, values ...string) {
	for _, v := range values {
		if err := f.Set(v); err != nil {
			fmt.Println("error:", err)
		}
	}
	fmt.Println(f.Names(), f.Show())
}

func twice(f *lib.IntFlag) int { return f.Get() * 2 }

func kind(f lib.Flag) string {
	switch f := f.(type) {
	case *lib.StringFlag:
		return "string " + f.Get()
	case *lib.IntFlag:
		return fmt.Sprint("int ", f.Get()+1)
	case *Tag:
		return fmt.Sprint("slice ", len(f.Get()))
	}
	return "other"
}

func main() {
	c := command{
		flags: []lib.Flag{
			&lib.StringFlag{Name: "name", Value: "you", Config: lib.StringConfig{TrimSpace: true}},
			&lib.IntFlag{Name: "times", Value: 1},
			&lib.Int8Flag{Name: "small", Config: lib.IntegerConfig{Base: 16}},
			&Tag{Name: "tag", Value: []string{"none"}},
		},
		level: &lib.IntFlag{Name: "level", Value: 4},
	}
	for _, f := range c.flags {
		fmt.Println(f.Show(), "/", kind(f))
	}
	set(c.flags[0], "  Go ")
	set(c.flags[1], "12", "x")
	set(c.flags[2], "7f", "80")
	set(c.flags[3], "a", "b")
	for _, f := range c.flags {
		fmt.Println(kind(f))
	}

	// A value of the alias in a struct field, copied as Go copies it.
	c.name.Name = "field"
	before := c.name
	set(&c.name, "x")
	fmt.Println(before.Show(), c.name.Show())

	set(c.level, "21")
	fmt.Println(twice(c.level))

	byName := map[string]*lib.StringFlag{"a": {Name: "a", Value: "1"}}
	fmt.Println(byName["a"].Show(), byName["a"].Get() == "1")

	pairs()
}

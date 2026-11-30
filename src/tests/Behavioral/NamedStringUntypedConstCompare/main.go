package main

import (
	"fmt"

	"NamedStringUntypedConstCompare/strconst"
)

// Mode is a defined string type compared against untyped string constants, as docker's
// container.NetworkMode compares against network.NetworkNone.
type Mode string

const local = "local"

func (m Mode) IsBridge() bool { return m == strconst.Bridge }

func (m Mode) IsHost() bool { return strconst.Host == m }

func (m Mode) IsLocal() bool { return m == local }

func (m Mode) NotBridge() bool { return m != strconst.Bridge }

func (m Mode) BeforeHost() bool { return m < strconst.Host }

func (m Mode) IsNone() bool { return string(m) == strconst.None }

func main() {
	for _, m := range []Mode{"bridge", "host", "local", "none", "nat"} {
		fmt.Println(m, m.IsBridge(), m.IsHost(), m.IsLocal(), m.NotBridge(), m.BeforeHost(), m.IsNone())
	}

	var m Mode = strconst.Bridge
	fmt.Println(m, m == strconst.Bridge, m != (strconst.Host))
}

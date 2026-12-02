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

// An expression switch builds its own `tag == label`: one label, and two in one case.
func (m Mode) Kind() string {
	switch m {
	case strconst.Bridge:
		return "bridge"
	case local, strconst.Host:
		return "local or host"
	}

	return "other"
}

// A constant EXPRESSION operand, beside a named constant that holds the same expression.
const bridgeX = strconst.Bridge + "x"

func (m Mode) IsBridgeX() bool { return m == strconst.Bridge+"x" && m == bridgeX }

// A constant expression with no literal, the constant on the left: red before the cure (CS9342).
func (m Mode) NotBH() bool { return strconst.Bridge+strconst.Host != m }

func main() {
	for _, m := range []Mode{"bridge", "host", "local", "none", "nat", "bridgex"} {
		fmt.Println(m, m.IsBridge(), m.IsHost(), m.IsLocal(), m.NotBridge(), m.BeforeHost(), m.IsNone(), m.Kind(), m.IsBridgeX(), m.NotBH())
	}

	var m Mode = strconst.Bridge
	fmt.Println(m, m == strconst.Bridge, m != (strconst.Host))
}

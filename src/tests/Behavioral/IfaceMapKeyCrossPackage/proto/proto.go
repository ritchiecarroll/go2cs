// Package proto plays golang.org/x/net/ipv4: a named integer type whose method set satisfies an interface
// declared in a package it does not import.
package proto

// ICMPType is a named integer, like ipv4.ICMPType.
type ICMPType int

const (
	TypeEchoReply ICMPType = 0
	TypeEcho      ICMPType = 8
)

// Protocol satisfies the importer's Type interface.
func (t ICMPType) Protocol() int { return 1 }

func (t ICMPType) String() string {
	switch t {
	case TypeEchoReply:
		return "echo reply"
	case TypeEcho:
		return "echo"
	}
	return "unknown"
}

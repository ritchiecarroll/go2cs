// Package proto plays golang.org/x/net/icmp's ipv4/ipv6 message types: a defined integer type in
// another package whose value method satisfies an interface declared by the consumer.
package proto

// ICMPType is a defined integer type with a value-receiver method.
type ICMPType int

// Protocol reports the type's protocol number.
func (t ICMPType) Protocol() int { return int(t) }

// TypeEcho and TypeReply are typed constants of the foreign defined type.
const (
	TypeEcho  ICMPType = 8
	TypeReply ICMPType = 0
)

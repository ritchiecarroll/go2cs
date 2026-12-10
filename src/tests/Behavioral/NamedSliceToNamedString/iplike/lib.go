// Package iplike declares a named byte slice in another package, the shape of net.IP
// (`type IP []byte`) that k8s.io/utils/net converts to its defined string type IPFamily.
package iplike

// IP is a named byte slice, as net.IP is.
type IP []byte

// Runes is a named rune slice.
type Runes []rune

// V4 returns a two-byte IP for the conversion tests.
func V4(a, b byte) IP { return IP{a, b} }

// P3I8s calls an exported f[E C, D I[E]] of another package at two pointers.
package main

import (
	"fmt"

	"P3I8s/lib"
)

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte           { return k.b }
func (k *smallKey) Seal(text string) string { return "small " + text + " " + string(k.b) }

type smallHolder struct{ k smallKey }

func (h *smallHolder) ID() string     { return "smallHolder" }
func (h *smallHolder) Key() *smallKey { return &h.k }

type largeKey struct{ b []byte }

func (k *largeKey) Bytes() []byte           { return k.b }
func (k *largeKey) Seal(text string) string { return "large " + text + " " + string(k.b) }

type largeHolder struct{ k largeKey }

func (h *largeHolder) ID() string     { return "largeHolder" }
func (h *largeHolder) Key() *largeKey { return &h.k }

func newSmall() (*smallHolder, error)        { return &smallHolder{smallKey{[]byte("s1")}}, nil }
func parseSmall(b []byte) (*smallKey, error) { return &smallKey{append(b, '+')}, nil }
func newLarge() (*largeHolder, error)        { return &largeHolder{largeKey{[]byte("l1")}}, nil }
func parseLarge(b []byte) (*largeKey, error) { return &largeKey{append(b, '*')}, nil }

func main() {
	lib.RoundTrip(newSmall, parseSmall)
	lib.RoundTrip(newLarge, parseLarge)
	s := &smallHolder{smallKey{[]byte("s2")}}
	l := &largeHolder{largeKey{[]byte("l2")}}
	fmt.Println(lib.Describe(s))
	fmt.Println(lib.Describe(l))
	fmt.Println(lib.Same(s, s.Key()), lib.Same(s, &smallKey{[]byte("s2")}))
	fmt.Println(lib.Same(l, l.Key()), lib.Same(l, &largeKey{[]byte("l2")}))
}

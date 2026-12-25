// P3I11 calls lib.Fill at a pointer element with a value holder and with a pointer holder.
package main

import (
	"fmt"

	"P3I11/lib"
)

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte { return k.b }

type vhold struct{ k *smallKey }

func (h vhold) Key() *smallKey { return h.k }

type phold struct{ k *smallKey }

func (h *phold) Key() *smallKey { return h.k }

func main() {
	m := map[string]*smallKey{}
	k := &smallKey{b: []byte{1, 2}}
	lib.Fill(m, "value holder", vhold{k})
	lib.Fill(m, "pointer holder", &phold{k})
	fmt.Println(m["value holder"] == k, m["pointer holder"] == k)
}

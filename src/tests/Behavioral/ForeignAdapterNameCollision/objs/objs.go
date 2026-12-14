// Package objs declares one struct that implements BOTH Object interfaces and casts its pointer to each, as
// k8s.io/apimachinery's unstructured.Unstructured does. The two records compose one adapter name, so this package's
// adapters are minted with the interface's package in the name: Itemжkinds_Object and Itemжmeta_Object.
package objs

import (
	"ForeignAdapterNameCollision/kinds"
	"ForeignAdapterNameCollision/meta"
)

// Item is an object with a kind and a name.
type Item struct {
	kind, name string
}

// Kind answers the item's kind.
func (i *Item) Kind() string { return i.kind }

// Name answers the item's name.
func (i *Item) Name() string { return i.name }

// New makes an item.
func New(kind, name string) *Item { return &Item{kind: kind, name: name} }

// AsKinds casts the item to kinds.Object here, in its own package.
func AsKinds(i *Item) kinds.Object { return i }

// AsMeta casts the item to meta.Object here, in its own package.
func AsMeta(i *Item) meta.Object { return i }

// ZeroSizeEmbedOfOtherPackage embeds another package's empty struct beside a field with no pointer in it, for a pointer
// method, as cloud.google.com/go/storage's options do. The empty struct shares its neighbour's bytes, so its field is
// readonly, and the promoted method took its receiver by reference from it (CS0192).
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"ZeroSizeEmbedOfOtherPackage/option"
	"ZeroSizeEmbedOfOtherPackage/option/adapter"
)

type config struct {
	useJSON bool
	limit   int
}

type storageOption interface {
	option.ClientOption
	ApplyStorage(*config)
}

type withJSON struct {
	adapter.Embeddable
	useJSON bool
}

func WithJSON() option.ClientOption { return &withJSON{useJSON: true} }

func (w *withJSON) ApplyStorage(c *config) { c.useJSON = w.useJSON }

type withLimit struct {
	option.Marker
	limit int
}

func WithLimit(limit int) option.ClientOption { return &withLimit{limit: limit} }

func (w *withLimit) ApplyStorage(c *config) { c.limit = w.limit }

type plain struct {
	n int32
	adapter.Embeddable
	m int32
}

func newConfig(settings *adapter.Settings, options ...option.ClientOption) (c config) {
	for _, o := range options {
		o.Apply(settings)

		if s, ok := o.(storageOption); ok {
			s.ApplyStorage(&c)
		}
	}

	return c
}

func main() {
	settings := &adapter.Settings{}
	fmt.Printf("%+v\n", newConfig(settings, WithJSON(), WithLimit(3), &plain{n: 1, m: 2}))
	fmt.Println(settings.Applied)

	var value withJSON
	value.useJSON = true
	value.Apply(settings)
	apply := value.Apply
	apply(settings)
	fmt.Println(value.useJSON, value.Kind(), len(settings.Applied))

	p := plain{n: 5, m: 6}
	p.Apply(settings)
	p.Embeddable.Apply(settings)
	p.Embeddable = adapter.Embeddable{}
	fmt.Println(p.n, p.m, unsafe.Sizeof(p), p.Kind(), len(settings.Applied))

	for _, v := range []any{value, &value, p, &p, withLimit{}, &withLimit{}} {
		_, isOption := v.(option.ClientOption)
		fmt.Println(reflect.TypeOf(v), reflect.TypeOf(v).NumMethod(), isOption)
	}

	heads()
	defined()
}

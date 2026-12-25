// Package al has aliases named like the framework's namespaces.
package al

import "P3ZF/lib"

type System = lib.System
type Microsoft = lib.Microsoft[int]
type Count = int

func New(name string) *System { return &System{Name: name} }
func Wrap(v int) Microsoft    { return Microsoft{V: v} }
func Names(ss ...System) (out []string) {
	for _, s := range ss {
		out = append(out, s.Name)
	}
	return
}

type Holder struct {
	System
	M   Microsoft
	Fn  func(System) Microsoft
	Sys map[string]*System
}

func (h Holder) Both() (System, Microsoft) { return h.System, h.M }

// Package sys declares an interface named System, as github.com/stealthrocket/wasi-go does.
package sys

import (
	"errors"
	"io/fs"
)

type System interface {
	Close() error
	Name() string
}

type unix struct{ name string }

func (u *unix) Close() error { return nil }
func (u *unix) Name() string { return u.name }

type wrap struct{ System }

func (w wrap) Open(name string) (fs.File, error) { return nil, errors.New("no " + name) }

type Named string

func (n Named) Close() error { return errors.New(string(n)) }
func (n Named) Name() string { return "named " + string(n) }

func New(name string) System      { return &unix{name} }
func FS(s System) fs.FS           { return wrap{s} }
func Wrap(s System) System        { return wrap{s} }
func WrapPointer(s System) System { return &wrap{s} }

type Pool[T System] struct{ items []T }

func (p *Pool[T]) Add(item T) { p.items = append(p.items, item) }
func (p *Pool[T]) Names() (names []string) {
	for _, item := range p.items {
		names = append(names, item.Name())
	}
	return
}

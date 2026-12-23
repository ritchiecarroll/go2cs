// Package storage has a type for each segment of its own path, OwnTypeNamedAsPath, registry and storage, and embeds them.
package storage

type registry struct{ limit int }

func New(limit int) *registry { return &registry{limit: limit} }

// repository embeds the type through a pointer, as distribution's registry/storage does.
type repository struct {
	*registry
	name string
}

func (r *registry) Repository(name string) *repository { return &repository{registry: r, name: name} }

func (r *repository) Describe() (string, int) { return r.name, r.limit }

// held embeds it by value, beside a field that points to it.
type held struct {
	registry
	next *registry
}

func (r *registry) Hold() held { return held{registry: *r, next: r} }

func (h held) Sum() int { return h.limit + h.next.limit }

// OwnTypeNamedAsPath is the first segment of the path, and generic.
type OwnTypeNamedAsPath[T any] struct{ items []T }

func (o *OwnTypeNamedAsPath[T]) Last() T { return o.items[len(o.items)-1] }

// storage is the last segment, the package's own name.
type storage struct{ name string }

func (s *storage) Rename(name string) { s.name = name }

type page struct {
	*OwnTypeNamedAsPath[int]
	*storage
	registry
}

func (r *registry) Page(n int) page {
	return page{&OwnTypeNamedAsPath[int]{items: []int{r.limit, n}}, &storage{"page"}, *r}
}

func (p page) Name() string { return p.name }

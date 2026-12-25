package storage

type registry struct{ limit int }

type repository struct {
	*registry
	name string
}

func (r *registry) Repository(name string) *repository { return &repository{registry: r, name: name} }

func (r *repository) Describe() (string, int) { return r.name, r.limit }

func New(limit int) *registry { return &registry{limit: limit} }

// held embeds it by value, and names the pointer's twin beside it.
type held struct {
	registry
	next *registry
}

func (r *registry) Hold() held { return held{registry: *r, next: r} }

func (h held) Sum() int { return h.limit + h.next.limit }

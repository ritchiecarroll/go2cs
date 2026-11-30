// Package ifacelib declares an interface with an unexported method, for a struct in another package to embed.
package ifacelib

type Hidden interface {
	tag() string
	Other() string
}

type tagger interface{ tag() string }

type Impl struct{ ID string }

func (i Impl) tag() string   { return "tag:" + i.ID }
func (i Impl) Other() string { return "other:" + i.ID }

// Tagged asserts v to this package's tagger: a struct of another package that embeds Hidden has tag() by
// promotion, and that tag() is this package's.
func Tagged(v any) string {
	if t, ok := v.(tagger); ok {
		return "true  " + t.tag()
	}

	return "false"
}

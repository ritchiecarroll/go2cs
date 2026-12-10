// Library half of the anonymous-interface identity guard (W1): a struct whose field is an ANONYMOUS interface
// spelled as a method list, a named interface with the same method set, and a function returning the field's value.
// AnonIfaceIdentityUser spells the identical interface its own ways and moves values across both packages.
package AnonIfaceIdentityLib

import "fmt"

// Finder is a named interface whose method set equals the anonymous Options.Resolver's.
type Finder interface {
	FindByName(name string) (int, error)
	FindByNumber(n int) (string, error)
}

// Options holds an anonymous interface field, as protobuf's UnmarshalOptions.Resolver does.
type Options struct {
	Resolver interface {
		FindByName(name string) (int, error)
		FindByNumber(n int) (string, error)
	}
	Depth int
}

// Table implements both methods.
type Table struct{ Base int }

func (t Table) FindByName(name string) (int, error) { return t.Base + len(name), nil }

func (t Table) FindByNumber(n int) (string, error) {
	if n < 0 {
		return "", fmt.Errorf("negative %d", n)
	}
	return fmt.Sprintf("n%d", n+t.Base), nil
}

// Use calls through the anonymous field.
func Use(o Options) string {
	if o.Resolver == nil {
		return "nil resolver"
	}
	i, _ := o.Resolver.FindByName("abc")
	s, _ := o.Resolver.FindByNumber(o.Depth)
	return fmt.Sprintf("%d %s", i, s)
}

// Get hands the field's value back out, typed by the anonymous interface.
func Get(o Options) interface {
	FindByName(name string) (int, error)
	FindByNumber(n int) (string, error)
} {
	return o.Resolver
}

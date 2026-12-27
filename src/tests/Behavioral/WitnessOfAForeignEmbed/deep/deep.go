package deep

import "fmt"

// Shower is published with its witnesses: Show is an exported function under it.
type Shower interface{ Show() string }

func Show[S Shower](xs []S) (r string) {
	for _, x := range xs {
		r += x.Show() + ";"
	}
	return
}

// Titled has no function of its own here, and embeds another package's interface.
type Titled interface {
	fmt.Stringer
	Title() string
}

// Holder is generic.
type Holder[V any] interface{ Held() V }

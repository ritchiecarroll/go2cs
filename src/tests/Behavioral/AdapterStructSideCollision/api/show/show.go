// Package show declares the interface one generation's values are shown through. Two generations
// share the package name, as the two pb packages do.
package show

// Shower is the v1 generation's interface.
type Shower interface {
	Show() string
}

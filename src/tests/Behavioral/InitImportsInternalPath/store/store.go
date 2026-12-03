// store owns the initialization log and initializes nothing of its own: no `init`, and a variable
// without an initializer, so a consumer needs no import hook for it.
package store

// Log records each package `init` in the order it ran.
var Log []string

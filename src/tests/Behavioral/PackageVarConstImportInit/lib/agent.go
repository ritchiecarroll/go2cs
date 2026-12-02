// Package lib declares a package variable whose initializer is a constant expression over a
// constant from a later file.
package lib

var UserAgent = "lib/" + Version

// Agent reads the variable from inside the package.
func Agent() string { return UserAgent }

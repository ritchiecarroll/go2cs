// A Go file named package_info.go. Converted as package_info.cs it would overwrite the package's
// metadata file, which the converter then fails to find its sections in.
package main

type Info struct {
	Name    string
	Version int
}

var Current = Info{Name: "pkg", Version: 3}

func (i Info) String() string {
	return i.Name
}

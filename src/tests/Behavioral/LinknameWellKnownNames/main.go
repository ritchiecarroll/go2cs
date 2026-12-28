// The names of the standard library that published modules reach through //go:linkname. Go's source lists the best known
// of these modules in a comment on each name ("Notable members of the hall of shame include"). Each one is pulled here
// with the signature a module declares for it, and called.
package main

import "fmt"

type test struct {
	name string
	run  func()
}

func main() {
	for _, names := range [][]test{runtimeNames, reflectNames, libraryNames} {
		for _, t := range names {
			fmt.Print(t.name, ": ")
			t.run()
		}
	}
}

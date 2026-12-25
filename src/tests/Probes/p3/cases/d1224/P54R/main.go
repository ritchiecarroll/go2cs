// Type parameters named like C#'s contextual keywords that go2cs escapes with '@'.
package main

import "fmt"

func a[file any](v file) file { return v }

func b[required, scoped any](x required, y scoped) (scoped, required) { return y, x }

func c[await any](v await) []await { return []await{v} }

type d[file any] struct{ v file }

func (x d[file]) get() file { return x.v }

func main() {
	fmt.Println(a(1), a("f"))
	fmt.Println(b(1, "s"))
	fmt.Println(c(2.5), d[int]{3}.get())
}

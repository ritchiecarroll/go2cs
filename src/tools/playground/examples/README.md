# Examples

The first twelve are the examples of Go's own playground, unchanged but for the lines that start with `// Title:` and `// Varies:`,
which `playground -record` reads and leaves out. The first is the name in the list. The second marks a program whose output
differs from run to run in Go too, so only its shape is compared.

`-record` runs each one, compares the C# program with the Go program, and writes the C# and the run to the image.

The last two are go2cs's own, after its performance tests Fib and Map (`src/tests/Performance`), where C# ran faster than Go.
They work for a few seconds, because the time on the page includes the start of .NET.

The twelve: from https://go.dev/play and https://github.com/golang/playground, under Go's BSD license ([LICENSE-GO](LICENSE-GO)).
Copyright (c) 2009, 2014 The Go Authors.

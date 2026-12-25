package main

import "if2/dep"

// A user's file whose name ends as a generated C# file's does.
func inGFile() string { return dep.Frames(0) }

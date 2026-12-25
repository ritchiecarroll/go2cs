package main

import "if3/dep"

// A user's file whose name ends as a generated C# file's does.
func inGFile() string { return dep.Frames(0) }

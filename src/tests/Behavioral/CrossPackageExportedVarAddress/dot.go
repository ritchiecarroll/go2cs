package main

import . "go/xpkgvar"

// The same two variables, named through a dot import.
func errAddress() *error       { return &ErrMissing }
func sharedAddress() **Counter { return &Shared }

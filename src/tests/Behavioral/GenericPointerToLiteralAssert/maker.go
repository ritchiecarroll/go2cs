package main

// mkEarlier is asserted in a file that comes before this one.
func mkEarlier[Q any](q []Q) any { return &struct{ Items []Q }{q} }

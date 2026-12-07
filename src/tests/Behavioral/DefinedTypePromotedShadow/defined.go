package main

// Data is defined over data in another file (runtime's export_test.go: type PallocData pallocData). Go gives it none
// of data's own methods, and every method data promotes: set and count from bits, bump from *tally.
type Data data

func (d *Data) Set(i uint) { (*data)(d).set(i) }

// A Go file named package_init.go. Converted as package_init.cs it would be replaced by the
// converter's own ordered package initializer of that name, taking these declarations with it.
package main

var started = boot()

func boot() string {
	return "boot:" + name
}

func init() {
	started += "+init"
}

package main

// Each function here ends in a panic. The C# file beside this one is written by hand: there each raises what .NET
// raises when it cannot do what converted code asks, which a recover must catch as it catches a panic.

func unsupported() int {
	panic("go2cs: stand-in: not supported")
}

func unsupportedOnSystem() int {
	panic("go2cs: stand-in: not supported on this system")
}

func unsupportedInInitializer() int {
	panic("go2cs: stand-in: not supported, found while a type starts")
}

func refusedInInitializer() int {
	panic("go2cs: stand-in: a named refusal, found while a type starts")
}

func noCode() int {
	panic("go2cs: stand-in: no code for a type")
}

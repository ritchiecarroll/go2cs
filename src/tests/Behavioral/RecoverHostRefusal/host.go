package main

// Each function here ends in a panic. The C# file beside this one is written by hand: there each raises what .NET
// raises when it cannot do what converted code asks, which a recover must catch as it catches a panic.

func unsupported() int {
	panic("go2cs: .NET does not support this operation: stand-in: not supported")
}

func unsupportedOnSystem() int {
	panic("go2cs: .NET does not support this operation on this system: stand-in: not supported on this system")
}

func unsupportedInInitializer() int {
	panic("go2cs: .NET does not support this operation: stand-in: not supported")
}

func refusedInInitializer() int {
	panic("go2cs: a named refusal, found while a type starts")
}

func noCode() int {
	panic("go2cs: .NET does not support this operation: stand-in: no code for a type")
}

package main

// Each ends in a refusal; host.cs, written by hand, raises what .NET or golib raises.

func unsupported() int { panic("go2cs: .NET does not support this operation: stand-in") }

func refusedInInitializer() int { panic("go2cs: named refusal in an initializer") }

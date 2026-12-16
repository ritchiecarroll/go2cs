namespace go.PackageBelowCommand.mw;

partial class sub_package {

public static @string Greet(@string who) { return "hello "u8 + who; }

partial struct Counter {
    public nint N;
}

internal static void Add⁔(/*this*/ ref Counter c, nint d) { c.N += d; }

} // end sub_package

namespace go.TypeNamedSystem;

partial class dot_package {

partial struct System {
    public nint N;
}

internal static @string Name⁔(/*this*/ System s) { return "dot"; }
internal static void Up⁔(/*this*/ ref System s) { s.N++; }

public delegate System Microsoft(nint _);

internal static partial @string Name⁔(/*this*/ Microsoft m) { return m(1).Name(); }

} // end dot_package

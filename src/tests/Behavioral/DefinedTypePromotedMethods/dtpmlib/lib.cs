namespace go.go;

using fmt = fmt_package;

partial class dtpmlib_package {

partial struct inner {
    internal nint n;
}

internal static void Bump⁔(/*this*/ ref inner @in, @string s) {
    @in.n++;
    fmt.Println("Bump", s, @in.n);
}

internal static nint Count⁔(/*this*/ inner @in) { return @in.n; }

internal static @string Name⁔(/*this*/ ref inner @in) { return "inner.Name"; }

partial struct Outer {
    /*embed*/ internal inner inner;
    public @string Tag;
}

internal static @string Own⁔(/*this*/ ref Outer o) { return "Outer.Own"; }

partial struct D /*Outer*/;

internal static void BumpTwice⁔(/*this*/ ref D d, @string s) {
    d.inner.Bump(s);
    d.inner.Bump(s);
}

internal static @string Name⁔(/*this*/ ref D d) { return "D.Name"; }

} // end dtpmlib_package

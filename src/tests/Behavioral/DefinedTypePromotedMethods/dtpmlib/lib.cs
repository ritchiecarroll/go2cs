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

// Go method set entry for 'D.Bump()', which Outer promotes from an embedded field; D is defined over it.
internal static void Bump⁔(/*this*/ ref D recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<D, Outer>(ref recvᴛ).inner.Bump(s);

// Go method set entry for 'D.Count()', which Outer promotes from an embedded field; D is defined over it.
internal static nint Count⁔(/*this*/ D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, Outer>(ref recvᴛ).inner.Count();

internal static void BumpTwice⁔(/*this*/ ref D d, @string s) {
    d.inner.Bump(s);
    d.inner.Bump(s);
}

internal static @string Name⁔(/*this*/ ref D d) { return "D.Name"; }

} // end dtpmlib_package

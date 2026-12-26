namespace go.EmbeddedFuncTypePromotion;

partial class fnlib_package {

public delegate nint Handler(nint x);

internal static partial nint Serve⁔(/*this*/ Handler h, nint x) { return h(x) * 10; }

internal static partial nint Twice⁔(/*this*/ Handler h, nint x) { return h(h(x)); }

partial interface Server {
    nint Serve(nint x);
}

public delegate nint Named();

internal static @string Name⁔(/*this*/ Named n) { return "Named"; }

public delegate T NamedOf<T>();

internal static @string Name⁔<T>(/*this*/ NamedOf<T> n) { return "NamedOf"; }

partial struct NamedMap /*map[@string, nint]*/;

internal static @string Name⁔(/*this*/ NamedMap n) { return "NamedMap"; }

partial struct Deep {
    /*embed*/ public Named Named;
}

} // end fnlib_package

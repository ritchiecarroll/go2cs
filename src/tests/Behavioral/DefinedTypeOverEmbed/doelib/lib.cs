namespace go.DefinedTypeOverEmbed;

partial class doelib_package {

partial struct Inner {
    public nint N;
}

internal static void Set⁔(/*this*/ ref Inner i, nint v) { i.N = v; }

internal static nint Get⁔(/*this*/ Inner i) { return i.N; }

partial struct Counter {
    public nint Hits;
}

internal static void Bump⁔(/*this*/ ref Counter c) { c.Hits++; }

partial struct Outer {
    /*embed*/ public Inner Inner;
    /*embed*/ public ж<Counter> Counter;
    public nint Own;
}

} // end doelib_package

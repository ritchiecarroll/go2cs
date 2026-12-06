namespace go.KeyedLiteralOmittedEmbed;

partial class lib_package {

partial struct Inner {
    public array<nint> V = new(2);
}

partial struct Outer {
    /*embed*/ public Inner Inner;
    public nint N;
}

partial struct hidden {
    public array<nint> W = new(3);
}

partial struct Sealed {
    /*embed*/ internal hidden hidden;
    public nint N;
}

internal static nint Len⁔(/*this*/ Sealed s) {
    s = s.ΔClone();

    return len(s.W);
}

internal static void Set⁔(/*this*/ ref Sealed s, nint i, nint v) { s.W[i] = v; }

internal static /*[3]*/ array<nint> Array⁔(/*this*/ Sealed s) {
    s = s.ΔClone();

    return s.W.Clone();
}

} // end lib_package

namespace go.CrossPackagePointerEmbedHop;

partial class hoplib_package {

partial struct C {
    public nint N;
}

internal static void Inc⁔(/*this*/ ref C c) { c.N++; }

partial struct Emb {
    public C S;
}

partial struct EI {
    public Emb In;
}

partial struct Session {
    /*embed*/ public ж<EI> EI;
}

} // end hoplib_package

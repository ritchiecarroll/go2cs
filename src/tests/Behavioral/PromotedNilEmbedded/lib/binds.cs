namespace go.PromotedNilEmbedded;

using fmt = fmt_package;

partial class lib_package {

partial struct Part {
    public nint N;
}

internal static void M⁔(/*this*/ ref Part p, nint _) { fmt.Print("ran "); }
internal static void Add⁔(/*this*/ ref Part p) { p.N++; }

partial struct Outer {
    /*embed*/ public Part Part;
}

partial struct hidden {
    /*embed*/ public Part Part;
}

partial struct Closed {
    /*embed*/ internal hidden hidden;
}

} // end lib_package

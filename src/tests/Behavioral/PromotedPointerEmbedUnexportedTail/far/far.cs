namespace go.PromotedPointerEmbedUnexportedTail;

partial class far_package {

partial struct ring {
    internal nint n;
}

internal static nint Spin⁔(/*this*/ ref ring r) {
    r.n += 10;
    return r.n;
}

internal static nint Peek⁔(/*this*/ ring r) { return r.n; }

partial struct Shell {
    /*embed*/ internal ring ring;
}

} // end far_package

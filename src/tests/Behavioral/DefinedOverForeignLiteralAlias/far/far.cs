namespace go.DefinedOverForeignLiteralAlias;

partial class far_package {

partial struct T {
    public nint V;
}

internal static nint Twice⁔(/*this*/ T t) { return t.V * 2; }

partial struct Pair<A, B> {
    public A ΔA;
    public B ΔB;
}
partial interface I {
    nint Twice();
}

} // end far_package

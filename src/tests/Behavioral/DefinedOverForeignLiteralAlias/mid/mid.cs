namespace go.DefinedOverForeignLiteralAlias;

using lib = go.DefinedOverForeignLiteralAlias.lib_package;
using far = go.DefinedOverForeignLiteralAlias.far_package;
using go.DefinedOverForeignLiteralAlias;
using io = io_package;

partial class mid_package {

public delegate @string MF(@string prefix, params variadic<far.T> xsʗp);
partial struct MS {
    public nint A;
    public nint B;
    public slice<DefinedOverForeignLiteralAlias.far_package.T> C; /*`json:"c,omitempty" xml:"x"`*/
    public map<@string, ж<DefinedOverForeignLiteralAlias.far_package.T>> D;
    public error E; /*`json:"-"`*/
}
partial struct MB {
    /*embed*/ public go.DefinedOverForeignLiteralAlias.lib_package.Base Base;
    /*embed*/ public ж<go.DefinedOverForeignLiteralAlias.far_package.T> T;
    /*embed*/ public io_package.Writer Writer;
    public nint N;
}
partial struct MG {
    public @string Key;
    public nint Val;
    public map<@string, nint> M;
}

internal static partial @string Call⁔(/*this*/ MF m) { return m("mid"); }
internal static void Add⁔(/*this*/ ref MS m, nint n) { m.A += n; }
internal static nint Own⁔(/*this*/ MB m) { return m.N + m.ID; }
public static MS New() { return (MS)lib.Make(); }

} // end mid_package

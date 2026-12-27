namespace go.SealedInterfaceBesideOwnMethod;

using emb = go.SealedInterfaceBesideOwnMethod.emb_package;
using go.SealedInterfaceBesideOwnMethod;

partial class trace_package {

partial interface Span :
    emb.Span
{
    @string Name();
    void End();
}

partial struct impl {
    /*embed*/ public go.SealedInterfaceBesideOwnMethod.emb_package.Base Base;
    internal @string name;
}

internal static @string Name⁔(/*this*/ ref impl i) { return i.name; }
internal static void End⁔(/*this*/ ref impl i) { }

public static Span New(@string name) { return new implжSpan(Ꮡ(new impl(name: name))); }

} // end trace_package

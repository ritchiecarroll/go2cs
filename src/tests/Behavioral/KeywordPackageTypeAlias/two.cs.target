namespace go;

using @in = KeywordPackageTypeAlias.in_package;
using KeywordPackageTypeAlias;

partial class main_package {

partial struct hold {
    internal @inꓸAny any;
    internal @inꓸFn f;
    internal @inꓸM m;
    internal @in.Kind k;
    internal @inꓸErr e;
    internal @inꓸI i;
}

internal static partial (hold h, @in.Kind k) mk() {
    hold h = default;
    @in.Kind k = default;

    h = new hold(any: @in.Lo, f: [GoFunc("mk.func1")] (nint i) => i * 2, m: new @inꓸM{["a"] = new @inꓸA(X: 5)}, k: @in.Lo, e: Ꮡ(new @in.E(N: 1)), i: new in_EᴠIᴛ1(new @in.E()));
    var (_, ok) = h.any._<@in.Kind>(ᐧ);
    if (ok) {
        k = (@in.Kind)h.f(3);
    }
    return (h, k);
}

internal static slice<T> gen<T>(T v) { return [v.ΔCopy()]; }

internal static partial (@inꓸI, nint) use(channel<@inꓸA> ch, ref @inꓸB p, Func<@inꓸA, @inꓸI> fn) {
    var evalᴛ1 = ᐸꟷ(ch);
    var evalᴛ2 = fn(evalᴛ1);
    var evalᴛ3 = gen<@inꓸA>(new @inꓸA());
    var evalᴛ4 = len(evalᴛ3);
    var evalᴛ5 = gen(new @inꓸB());
    return (evalᴛ2, p.Y + evalᴛ4 + len(evalᴛ5));
}

} // end main_package

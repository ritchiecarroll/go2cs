namespace go;

using fmt = fmt_package;
using lib = GenericConstraintProxy.lib_package;
using GenericConstraintProxy;

partial class main_package {

internal static (T, bool) find<T>(any v) {
    var (found, ok) = v._<T>(ᐧ);
    return (found.ΔCopy(), ok);
}

internal static partial nint lenOf<T>(any v)
    where T : lener
{
    var (found, ok) = find<T>(v); if (ok) {
        return found.Len();
    }
    return -1;
}

internal static partial nint must<T, TΔlener>(any v)
    where TΔlener : struct, lenerΔshape<T>
{ return TΔlener.Len(v._<T>()); }

internal static partial @string kind<T>(any v)
    where T : lener
{
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case {} Δfound when Δfound._<T>(out var found): {
        found = found.ΔCopy();
        return fmt.Sprint("T ", found.Len());
    }
    case {} Δfound when Δfound._<lener>(out var found): {
        return fmt.Sprint("lener ", found.Len());
    }}
    return "other";
}

internal static partial bool holds<T>(T a, any v)
    where T : lener
{
    a = a.ΔCopy();

    return a.Len() > 0 && AreEqual(v, ((any)(a).OrTypedNilOf()));
}

internal static partial nint store<T, TΔlener>(T aʗp, T b)
    where TΔlener : struct, lenerΔshape<T>
{
    ref var a = ref heap(aʗp.ΔCopy(), out var Ꮡa);

    set(Ꮡa, b);
    return TΔlener.Len(a);
}

internal static void set<T>(any target, T b) {
    var (p, ok) = target._<ж<T>>(ᐧ, []); if (ok) {
        assign(p, b);
    }
}

partial struct other {
    internal nint n;
}

internal static nint Len(this ref other o) { return 10 * o.n; }

partial struct length /*num:nint*/;

internal static nint Len(this length l) { return (nint)l; }

internal static partial void attempt(@string name, Func<nint> call) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, r);
        }
    }, ref ᒐ);
    fmt.Println(name, call());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void asserted() {
    var three = Ꮡ(new sized(3));
    lener asLener = new sizedжlener(three);
    var o = Ꮡ(new other(4));

    fmt.Println(lenOf<sizedжlenerᴾ>(three.OrTypedNil()), lenOf<sizedжlenerᴾ>(asLener), lenOf<sizedжlenerᴾ>(o.OrTypedNil()), lenOf<sizedжlenerᴾ>((nint)3), lenOf<sizedжlenerᴾ>(default));
    fmt.Println(lenOf<otherжlenerᴾ>(o.OrTypedNil()), lenOf<lener>(o.OrTypedNil()), lib.LenOf<ж<sized>, lib.LenerΔshapeDyn<ж<sized>>>(three.OrTypedNil()), lib.LenOf<ж<sized>, lib.LenerΔshapeDyn<ж<sized>>>(o.OrTypedNil()));
    fmt.Println(lenOf<length>((length)6), lenOf<length>(three.OrTypedNil()), lenOf<sizedжlenerᴾ>((length)6), lib.LenOf<length, lib.LenerΔshapeDyn<length>>((length)7));
    fmt.Println(kind<sizedжlenerᴾ>(three.OrTypedNil()), kind<sizedжlenerᴾ>(o.OrTypedNil()), kind<sizedжlenerᴾ>(default), kind<sizedжlenerᴾ>((nint)3), kind<lener>(three.OrTypedNil()));
    fmt.Println(holds<sizedжlenerᴾ>(three, three.OrTypedNil()), holds<sizedжlenerᴾ>(three, o.OrTypedNil()), holds<sizedжlenerᴾ>(three, Ꮡ(new sized(3))));
    fmt.Println(store<ж<sized>, sizedжlenerΔshape>(three, Ꮡ(new sized(5))));

    var (found, ok) = find<ж<sized>>(three.OrTypedNil());
    found.n = 4;
    fmt.Println(three.n, ok, found == three);

    ж<sized> none = default;
    var noneʗ1 = none;
    attempt("nil pointer found:", [GoFunc("asserted.func1")] () => lenOf<sizedжlenerᴾ>(noneʗ1.OrTypedNil()));
    var noneʗ2 = none;
    attempt("nil pointer found, by case:", [GoFunc("asserted.func2")] () => len(kind<sizedжlenerᴾ>(noneʗ2.OrTypedNil())));
    var oʗ1 = o;
    attempt("another type:", [GoFunc("asserted.func3")] () => must<ж<sized>, sizedжlenerΔshape>(oʗ1.OrTypedNil()));
    attempt("no value:", [GoFunc("asserted.func4")] () => must<ж<sized>, sizedжlenerΔshape>(default));
}

} // end main_package

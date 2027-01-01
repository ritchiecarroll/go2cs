namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = ErrorConstraintEmbedAndClosure.lib_package;
using ErrorConstraintEmbedAndClosure;

partial class main_package {

partial interface failure :
    error
{
}

partial struct ptrErr {
    internal @string s;
}

internal static @string Error(this ref ptrErr p) { return p.s; }

partial struct valErr {
    internal @string s;
}

internal static @string Error(this valErr v) { return v.s; }

internal static partial bool @in<E>(Func<E> f, any x) {
    [GoFunc("in[...].func1")] bool t() {
        var (_, ok) = x._<E>(ᐧ);
        return ok;
    }
    return t();
}

internal static Func<(E, bool)> kept<E>(any x) {
    return [GoFunc("kept[...].func1")] () => {
        var (e, ok) = x._<E>(ᐧ);
        return (e.ΔCopy(), ok);
    };
}

internal static bool /*ok*/ deferred<E>(any x) { bool ok = default; GoFrame ᒐ = default; try {
    defer([GoFunc("deferred[...].func1")] () => {
        (_, ok) = x._<E>(ᐧ);
    }, ref ᒐ);
    ok = false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return ok; }

internal static partial void closures() {
    var values = slice<any>([Ꮡ(new ptrErr("p")), new valErr("v"), Ꮡ(new valErr("pv")), Ꮡ(new wrapErr(errors.New("e"))), new wrapErr(errors.New("ev")), errors.New("plain"), (nint)7, default, (ж<ptrErr>)nil]);
    foreach (var (i, x) in range(values)) {
        fmt.Println(i, @in<ж<ptrErr>>(default, x), @in<valErr>(default, x), @in<ж<wrapErr>>(default, x), @in<wrapErr>(default, x), @in<error>(default, x));
        fmt.Println(i, lib.In<ж<ptrErr>>(default, x), lib.In<valErr>(default, x), lib.In<ж<wrapErr>>(default, x), lib.In<wrapErr>(default, x), lib.In<error>(default, x));
        var (_, a) = lib.Named<ж<ptrErr>>(default, x);
        var (_, b) = lib.Named<ж<wrapErr>>(default, x);
        var (_, c) = kept<ж<ptrErr>>(x)();
        var (_, d) = kept<ж<wrapErr>>(x)();
        fmt.Println(i, a, b, c, d, deferred<ж<ptrErr>>(x), deferred<ж<wrapErr>>(x));
        if (i < 8) {
            fmt.Println(i, lib.Deep<ж<ptrErr>, lib.errorΔshapeDyn<ж<ptrErr>>>(default, x), lib.Deep<ж<wrapErr>, lib.errorΔshapeDyn<ж<wrapErr>>>(default, x), lib.Deep<valErr, lib.errorΔshapeDyn<valErr>>(default, x));
        }
    }
}

} // end main_package

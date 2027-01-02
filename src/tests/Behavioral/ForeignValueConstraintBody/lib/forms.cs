namespace go.ForeignValueConstraintBody;

using fmt = fmt_package;
using slices = slices_package;
using util = go.ForeignValueConstraintBody.util_package;
using go.ForeignValueConstraintBody;

partial class lib_package {

public static partial @string Each<S, SΔStringer>(Action<S> f, S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    f(s);
    return SΔStringer.String(s);
}

public static partial @string Outer<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    return Each<S, SΔStringer>([GoFunc("Outer[...].func1")] (S _) => {
    }, s);
}

public static partial bool Has<K, KΔKeyed>(slice<K> ks, K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    return slices.Contains(ks, k) && KΔKeyed.String(k) != ""u8;
}

public static partial nint At<K, KΔKeyed>(slice<K> ks, K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    _ = KΔKeyed.String(k);
    return slices.Index(ks, k);
}

public static partial @string Expr<K, KΔKeyed>(K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    var f = ((Func<K, @string>)([GoWrapper("Expr[...].K.String")] (p0) => KΔKeyed.String(p0)));
    return f(k);
}

public static partial @string Is<K, KΔKeyed>(K k, any v)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<K>(out var _): {
        return KΔKeyed.String(k);
    }}

    return "other";
}

public static partial bool Blank<K, KΔKeyed>(K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    return AreEqual(k, util.Zero<K>()) || KΔKeyed.String(k) == ""u8;
}

public static partial slice<@string> /*out*/ Names<T, TΔStringer>(Func<nint, T> get, nint n)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    slice<@string> @out = default;

    foreach (var i in range(n)) {
        @out = append(@out, TΔStringer.String(get(i)));
    }
    return @out;
}

public delegate @string Option<T>(ж<T> _);

public static partial @string Apply<T, TΔStringer>(T vʗp, params variadic<Option<T>> optionsʗp)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    var options = optionsʗp.sslice();
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    @string s = TΔStringer.String(v);
    foreach (var (_, o) in range(options)) {
        s += o(Ꮡv) + TΔStringer.String(v);
    }
    return s;
}

public partial interface Same_T /*dyn*/ {
    @string String();
}

public static partial @string /*s*/ Same<T>(T a, T b)
    where T : Same_T { @string s = default; GoFrame ᒐ = default; try
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    defer([GoFunc("Same[...].func1")] () => {
        var e = recover(); if (e != nil) {
            s = fmt.Sprint("panic ", e);
        }
    }, ref ᒐ);
    s = fmt.Sprint(AreEqual(a, b), " ", b.String());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

partial struct Box<T, TΔKeyed>
    where TΔKeyed : struct, KeyedΔshape<T>
{
    public T V;
}

internal static partial bool Is⁔<T, TΔKeyed>(/*this*/ Box<T, TΔKeyed> b, T v)
    where TΔKeyed : struct, KeyedΔshape<T>
{
    v = v.ΔCopy();

    return AreEqual(b.V, v) && TΔKeyed.String(b.V) == TΔKeyed.String(v);
}

partial struct Named {
    /*embed*/ public fmt_package.Stringer Stringer;
}

} // end lib_package

namespace go.ForeignValueTypeConstraint;

using fmt = fmt_package;
using strings = strings_package;

partial class lib_package {

public static partial @string Describe<S>(S s)
    where S : fmt.Stringer
{ return "<"u8 + s.String() + ">"u8; }

public static S Pick<S>(bool first, S a, S b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (first) {
        return a;
    }
    return b;
}

public static partial @string Join<S, SΔStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var parts = slice<@string>([]);
    foreach (var (_, s) in range(ss)) {
        parts = append(parts, SΔStringer.String(s));
    }
    return strings.Join(parts, ",");
}

public static partial @string Variadic<S, SΔStringer>(params variadic<S> ssʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var ss = ssʗp.slice();

    return Join<S, SΔStringer>(ss);
}

public static (S, S, @string) Both<S>(S a, S b)
    where S : fmt.Stringer
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (b.ΔCopy(), a.ΔCopy(), Describe(a) + Describe(b));
}

public static partial @string Kind<S>(S s)
    where S : fmt.Stringer
{
    s = s.ΔCopy();

    _ = s.String();
    return fmt.Sprintf("%T"u8, (s).OrTypedNilOf());
}

partial interface Server {
    nint Serve(nint _);
}

public static partial nint Run<S>(S s, nint v)
    where S : Server
{ return s.Serve(v); }

public delegate nint HandlerFunc(nint _);

internal static partial nint Serve⁔(/*this*/ HandlerFunc h, nint v) { return h(v); }

public static partial @string Zero<S, SΔStringer>()
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    S s = builtin.GoZero<S>();
    return SΔStringer.String(s);
}

public static partial @string Assert<S, SΔStringer>(any x)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var (s, ok) = x._<S>(ᐧ); if (ok) {
        return SΔStringer.String(s);
    }
    return "no";
}

public static partial S /*r*/ Named<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    S r = builtin.GoZero<S>();
    s = s.ΔCopy();

    if (SΔStringer.String(s) != ""u8) {
        r = s;
    }
    return r;
}

public static partial @string Load<S, SΔStringer>(ж<S> Ꮡs)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    ref var s = ref Ꮡs.DerefOrNull();

    return SΔStringer.String((s));
}

public static partial @string Receive<S, SΔStringer>(channel<S> c)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return SΔStringer.String((ᐸꟷ(c))); }

public partial interface Keys_S /*dyn*/ :
    fmt.Stringer
{
}

public static partial nint Keys<S, SΔKeys_S>(map<S, nint> m)
    where SΔKeys_S : struct, Keys_SΔshape<S>
{
    nint n = 0;
    foreach (var (k, v) in m) {
        n += v * len(SΔKeys_S.String(k));
    }
    return n;
}

partial struct Set<S, SΔStringer>
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    internal map<@string, S> m;
}

internal static partial void Add⁔<S, SΔStringer>(/*this*/ ref Set<S, SΔStringer> t, S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    if (t.m == nil) {
        t.m = new map<@string, S>{};
    }
    var evalᴛ1 = SΔStringer.String(s);
    t.m[evalᴛ1] = s.ΔCopy();
}

internal static nint Len⁔<S, SΔStringer>(/*this*/ ref Set<S, SΔStringer> t)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return len(t.m); }

} // end lib_package

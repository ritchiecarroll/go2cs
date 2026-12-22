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

public static @string Join<S>(slice<S> ss)
    where S : fmt.Stringer
{
    var parts = slice<@string>([]);
    foreach (var (_, s) in range(ss)) {
        parts = append(parts, s.String());
    }
    return strings.Join(parts, ",");
}

public static @string Variadic<S>(params variadic<S> ssʗp)
    where S : fmt.Stringer
{
    var ss = ssʗp.slice();

    return Join(ss);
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

public static partial @string Zero<S>()
    where S : fmt.Stringer
{
    S s = builtin.GoZero<S>();
    return s.String();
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

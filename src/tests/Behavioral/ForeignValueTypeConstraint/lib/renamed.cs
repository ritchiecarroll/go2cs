namespace go.ForeignValueTypeConstraint;

using fmt = fmt_package;
using u = unsafe_package;

partial class lib_package {

partial struct pair {
    internal int8 a;
    internal int64 b;
}

public static partial @string RenamedSize<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(SΔStringer.String(s), u.Sizeof(s), u.Alignof(typeof(S)), /* u.Sizeof(pair{}) */ (uintptr)16, /* u.Offsetof(pair{}.b) */ (uintptr)8);
}

public static partial @string Name<S>(S s)
    where S : fmt.Stringer
{
    s = s.ΔCopy();

    return fmt.Sprintf("%s %T %v"u8, s.String(), (s.ΔCopy()).OrTypedNilOf(), ((any)(s).OrTypedNilOf()) != nil);
}

public static partial (nint, S) Last<S>(slice<S> ss)
    where S : fmt.Stringer
{
    if (len(ss) > 3) {
        _ = ss[3].String();
    }

    return (len(ss), ss[len(ss) - 1].ΔCopy());
}

public static partial S First<S>(slice<S> ss)
    where S : fmt.Stringer
{
    _ = ss[0].String();
    return ss[0].ΔCopy();
}

} // end lib_package

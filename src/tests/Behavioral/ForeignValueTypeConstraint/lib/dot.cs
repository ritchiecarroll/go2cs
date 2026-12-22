namespace go.ForeignValueTypeConstraint;

using fmt = fmt_package;
using static unsafe_package;

partial class lib_package {

public static partial @string DotSize<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(SΔStringer.String(s), Sizeof(s), Alignof(typeof(S)), Alignof(typeof(S)));
}

public static partial @string From<S, SΔStringer>(int64 n)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    ref var v = ref heap<int64>(n, out var Ꮡv);
    var s = ~Ꮡv.Reinterpret<int64, S>();
    return SΔStringer.String(s);
}

} // end lib_package

namespace go.ForeignValueTypeConstraint;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using util = go.ForeignValueTypeConstraint.lib.util_package;
using go.ForeignValueTypeConstraint.lib;

partial class lib_package {

partial interface Keyed {
    @string String();
}

public static partial bool SameUtil<K>(K a, K b)
    where K : Keyed
{
    a = a.ΔCopy();

    return util.Same(a, b) && a.String() != ""u8;
}

public static partial @string IdentUtil<S>(S s)
    where S : fmt.Stringer
{ return util.Ident(s).String(); }

public static partial @string Size<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(SΔStringer.String(s), @unsafe.Sizeof(s), @unsafe.Alignof(typeof(S)));
}

public static partial @string Bits<S, SΔStringer>(S sʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    ref var s = ref heap(sʗp.ΔCopy(), out var Ꮡs);

    var p = Ꮡs;
    return fmt.Sprint(SΔStringer.String(s), ~p.Reinterpret<S, int64>());
}

public static partial @string Data<S, SΔStringer>(params variadic<S> ssʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var ss = ssʗp.slice();

    return fmt.Sprint(SΔStringer.String(ss[0]), ~@unsafe.SliceData(ss).Reinterpret<S, int64>());
}

public static partial @string SizeUtil<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(SΔStringer.String(s), util.Size(s));
}

public static partial @string Counted<S>(S s)
    where S : fmt.Stringer
{
    s = s.ΔCopy();

    var n = (int32)len(s.String());
    return fmt.Sprint(s.String(), /* unsafe.Sizeof(n) */ (uintptr)4);
}

} // end lib_package

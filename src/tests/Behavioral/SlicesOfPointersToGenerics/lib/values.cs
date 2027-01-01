namespace go.SlicesOfPointersToGenerics;

using fmt = fmt_package;
using slices = slices_package;
using strings = strings_package;

partial class lib_package {

partial interface Keyed {
    @string String();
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

public static partial @string /*r*/ Join<S, SΔStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    @string r = default;

    foreach (var (_, s) in range(ss)) {
        r += SΔStringer.String(s) + ";"u8;
    }
    return r;
}
public static partial slice<@string> /*r*/ Strings<S, SΔStringer>(params variadic<S> ssʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    slice<@string> r = default;
    var ss = ssʗp.sslice();

    foreach (var (_, s) in range(ss)) {
        r = append(r, SΔStringer.String(s));
    }
    return r;
}
public static slice<@string> Upper<S, SΔStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var r = Strings<S, SΔStringer>(ss.ꓸꓸꓸ);
    foreach (var i in range(len(r))) {
        r[i] = strings.ToUpper(r[i]);
    }
    return r;
}

} // end lib_package

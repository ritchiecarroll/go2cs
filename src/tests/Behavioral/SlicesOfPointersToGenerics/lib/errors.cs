namespace go.SlicesOfPointersToGenerics;

partial class lib_package {

public static partial @string /*r*/ Texts<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    @string r = default;

    foreach (var (_, e) in range(es)) {
        r += EΔerror.Error(e) + ";"u8;
    }
    return r;
}

public static partial @string After<E, EΔerror>(Action f, params variadic<E> esʗp)
    where EΔerror : struct, errorΔshape<E>
{
    var es = esʗp.slice();

    f();
    return Texts<E, EΔerror>(es);
}

} // end lib_package

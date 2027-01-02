namespace go.WitnessOfAForeignEmbed;

using errors = errors_package;
using fmt = fmt_package;
using net = net_package;
using sort = sort_package;
using strings = strings_package;
using deep = go.WitnessOfAForeignEmbed.deep_package;
using System.Runtime.CompilerServices;
using go.WitnessOfAForeignEmbed;

partial class lib_package {

partial interface Entity :
    fmt.Stringer
{
    nint ID();
}

public static partial @string Join<S, SΔStringer>(slice<S> xs, @string sep)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    slice<@string> ss = default;
    foreach (var (_, x) in range(xs)) {
        ss = append(ss, SΔStringer.String(x));
    }
    return strings.Join(ss, sep);
}
public static partial @string List<E, EΔEntity>(slice<E> xs)
    where EΔEntity : struct, EntityΔshape<E>
{ return fmt.Sprint(EΔEntity.ID(xs[0]), " ", Join<E, EΔEntity>(xs, "+")); }

partial struct Store<E, EΔEntity>
    where EΔEntity : struct, EntityΔshape<E>
{
    internal slice<E> items;
}

internal static ж<Store<E, EΔEntity>> Add⁔<E, EΔEntity>(/*this*/ ж<Store<E, EΔEntity>> Ꮡs, params variadic<E> xsʗp)
    where EΔEntity : struct, EntityΔshape<E>
{
    var xs = xsʗp.sslice();
    ref var s = ref Ꮡs.DerefOrNull();

    s.items = appendꓸꓸꓸ(s.items, xs);
    return Ꮡs;
}

internal static @string String⁔<E, EΔEntity>(/*this*/ ref Store<E, EΔEntity> s)
    where EΔEntity : struct, EntityΔshape<E>
{ return List<E, EΔEntity>(s.items) + "|"u8 + Join<E, EΔEntity>(s.items, ","); }

partial interface Failure :
    error
{
    nint Code();
}

internal static partial @string /*r*/ texts<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    @string r = default;

    foreach (var (_, e) in range(es)) {
        r += EΔerror.Error(e) + ";"u8;
    }
    return r;
}
public static partial @string Failures<F, FΔFailure>(slice<F> fs)
    where FΔFailure : struct, FailureΔshape<F>
{
    var fsʗ1 = fs;
    sort.Slice(fs, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Failures[...].func1")] (nint i, nint j) => FΔFailure.Code(fsʗ1[i]) < FΔFailure.Code(fsʗ1[j]));
    return texts<F, FΔFailure>(fs) + errors.Join(all<F, FΔFailure>(fs).ꓸꓸꓸ).Error();
}
internal static slice<error> /*r*/ all<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    slice<error> r = default;

    foreach (var (_, e) in range(es)) {
        r = append(r, (error)(((any)(e.ΔCopy()).OrTypedNilOf())?._<error>()));
    }
    return r;
}

public static partial @string Net<N, NΔError>(slice<N> ns)
    where NΔError : struct, netꓸErrorΔshape<N>
{ return fmt.Sprint(NΔError.Timeout(ns[0]), " ", texts<N, NΔError>(ns)); }

partial interface Item :
    deep.Titled,
    deep.Shower,
    deep.Holder<nint>,
    Entity
{
}

internal static partial slice<V> /*r*/ held<V, H, HΔHolder>(slice<H> hs)
    where HΔHolder : struct, deepꓸHolderΔshape<H, V>
{
    slice<V> r = default;

    foreach (var (_, h) in range(hs)) {
        r = append(r, HΔHolder.Held(h));
    }
    return r;
}
public static partial @string Items<I, IΔItem, IΔdeepꓸShower>(slice<I> @is)
    where IΔItem : struct, ItemΔshape<I>
    where IΔdeepꓸShower : struct, deep.ShowerΔshape<I>
{
    assign(ref @is[len(@is) - 1], @is[0]);
    return fmt.Sprint(IΔItem.Title(@is[0]), " ", Join<I, IΔItem>(@is, "&"), " ", deep.Show<I, IΔdeepꓸShower>(@is), " ", List<I, IΔItem>(@is), " ", held<nint, I, IΔItem>(@is), " ", IΔItem.Show(@is[0]), IΔItem.Held(@is[0]), IΔItem.String(@is[0]));
}

} // end lib_package

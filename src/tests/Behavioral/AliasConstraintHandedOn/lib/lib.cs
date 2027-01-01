global using Messager = go.AliasConstraintHandedOn.lib_package.Messagerᴛ1;
global using Wide = go.AliasConstraintHandedOn.lib_package.Wideᴛ1;
global using Again = go.AliasConstraintHandedOn.lib_package.Messagerᴛ1;

namespace go.AliasConstraintHandedOn;

using fmt = fmt_package;
using strings = strings_package;

partial class lib_package {

partial interface Messagerᴛ1 /*dyn*/ {
    @string Message();
}
partial interface Wideᴛ1 /*dyn*/ :
    Named
{
    nint ID();
}

partial interface Entity :
    Messager
{
    nint ID();
}
partial interface Named {
    @string Message();
}
// type Holder[T any] = interface{ Get() T }

partial interface Spelled {
    nint ID();
    @string Message();
}

public static partial @string Written<E, EΔSpelled>(slice<E> xs, Action f)
    where EΔSpelled : struct, SpelledΔshape<E>
{
    @string s = Join<E, MessagerΔshapeViaSpelled<E, EΔSpelled>>(xs);
    f();
    return s + "|"u8 + Join<E, MessagerΔshapeViaSpelled<E, EΔSpelled>>(xs);
}

public static partial T Get<T, H, HΔHolder>(slice<H> hs, Action f)
    where HΔHolder : struct, HolderΔshape<H, T>
{
    f();
    return HΔHolder.Get(hs[len(hs) - 1]);
}

public static partial @string Join<S, SΔMessager>(slice<S> xs)
    where SΔMessager : struct, MessagerΔshape<S>
{
    slice<@string> ss = default;
    foreach (var (_, x) in range(xs)) {
        ss = append(ss, SΔMessager.Message(x));
    }
    return strings.Join(ss, " ");
}

internal static partial @string /*r*/ texts<S, SΔMessager>(slice<S> xs)
    where SΔMessager : struct, MessagerΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔMessager.Message(x) + ";"u8;
    }
    return r;
}

public static partial @string /*r*/ Names<S, SΔNamed>(slice<S> xs)
    where SΔNamed : struct, NamedΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔNamed.Message(x) + ","u8;
    }
    return r;
}

public static partial @string List<E, EΔEntity>(slice<E> xs)
    where EΔEntity : struct, EntityΔshape<E>
{ return fmt.Sprint(EΔEntity.ID(xs[0]), " ", Join<E, MessagerΔshapeViaEntity<E, EΔEntity>>(xs), " ", texts<E, MessagerΔshapeViaEntity<E, EΔEntity>>(xs)); }
public static @string Two<E, EΔEntity>(slice<E> xs)
    where EΔEntity : struct, EntityΔshape<E>
{ return List<E, EΔEntity>(xs) + "|"u8 + fmt.Sprint(len(xs)); }
public static partial @string Aliased<E, EΔWide>(slice<E> xs)
    where EΔWide : struct, WideΔshape<E>
{
    return fmt.Sprint(EΔWide.ID(xs[0]), " ", Names<E, EΔWide>(xs));
}

public static partial @string Watch<E, EΔEntity>(slice<E> xs, Action f)
    where EΔEntity : struct, EntityΔshape<E>
{
    @string s = first<E, EΔEntity>(xs);
    f();
    return s + " "u8 + first<E, EΔEntity>(xs);
}

internal static partial @string first<E, EΔEntity>(slice<E> xs)
    where EΔEntity : struct, EntityΔshape<E>
{ return EΔEntity.Message(xs[0]); }

} // end lib_package

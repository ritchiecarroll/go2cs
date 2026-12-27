global using Messager = go.AliasConstraintHandedOn.lib_package.Messagerᴛ1;
global using Wide = go.AliasConstraintHandedOn.lib_package.Wideᴛ1;

namespace go.AliasConstraintHandedOn;

using fmt = fmt_package;
using strings = strings_package;

partial class lib_package {

partial interface Messagerᴛ1 /*dyn*/ {
    @string Message();
}
partial interface Wideᴛ1 /*dyn*/ {
    @string Message();
    nint ID();
}

partial interface Entity {
    nint ID();
    @string Message();
}
partial interface Named {
    @string Message();
}

public static @string Join<S>(slice<S> xs)
    where S : Messager
{
    slice<@string> ss = default;
    foreach (var (_, x) in range(xs)) {
        ss = append(ss, x.Message());
    }
    return strings.Join(ss, " ");
}

internal static @string /*r*/ texts<S>(slice<S> xs)
    where S : Messager
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += x.Message() + ";"u8;
    }
    return r;
}

public static @string /*r*/ Names<S>(slice<S> xs)
    where S : Named
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += x.Message() + ","u8;
    }
    return r;
}

public static partial @string List<E>(slice<E> xs)
    where E : Entity
{ return fmt.Sprint(xs[0].ID(), " ", Join(xs), " ", texts(xs)); }
public static @string Two<E>(slice<E> xs)
    where E : Entity
{ return List(xs) + "|"u8 + fmt.Sprint(len(xs)); }
public static partial @string Aliased<E>(slice<E> xs)
    where E : Wide
{
    return fmt.Sprint(xs[0].ID(), " ", Names(xs));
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

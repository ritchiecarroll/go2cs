namespace go.ErrorConstraintEmbedAndClosure;

using errors = errors_package;
using System.Runtime.CompilerServices;

partial class lib_package {

partial struct Errs<E, EΔerror>
    where EΔerror : struct, errorΔshape<E>
{
    internal slice<E> list;
}

internal static void Add⁔<E, EΔerror>(/*this*/ ref Errs<E, EΔerror> e, E v)
    where EΔerror : struct, errorΔshape<E>
{ e.list = append(e.list, v.ΔCopy()); }

internal static partial @string Texts⁔<E, EΔerror>(/*this*/ ref Errs<E, EΔerror> e)
    where EΔerror : struct, errorΔshape<E>
{
    @string s = "";
    foreach (var (_, v) in range(e.list)) {
        s += EΔerror.Error(v) + ";"u8;
    }
    return s;
}

internal static bool Find⁔<E, EΔerror>(/*this*/ ref Errs<E, EΔerror> e, error err)
    where EΔerror : struct, errorΔshape<E>
{
    ref var t = ref heap(builtin.GoZero<E>(), out var Ꮡt);
    return errors.As(err, Ꮡt);
}

public static partial @string Text<E>(E v)
    where E : error
{ return v.Error(); }

public partial interface failure :
    error
{
}

public static partial bool In<E>(Func<E> f, any x) {
    [GoFunc("In[...].func1")] bool t() {
        var (_, ok) = x._<E>(ᐧ);
        return ok;
    }
    return t();
}

public static (E, bool) Named<E>(Func<E> f, any x) {
    ref var e = ref heap(builtin.GoZero<E>(), out var Ꮡe);
    bool ok = default;
    func([GoFunc("Named[...].func1")] () => {
        (var eᴛ1, ok) = x._<E>(ᐧ);
        assign(ref Ꮡe.ValueSlot, eᴛ1);
    })();
    return (e.ΔCopy(), ok);
}

public static partial @string Deep<E, EΔerror>(Func<E> f, any x)
    where EΔerror : struct, errorΔshape<E>
{
    return func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Deep[...].func1")] @string () => {
        return func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Deep[...].func1.1")] @string () => {
            switch (x.type()) {
            case {} Δv when Δv._<E>(out var v): {
                v = v.ΔCopy();
                return "yes "u8 + EΔerror.Error(v);
            }
            default: {
                var v = x;
                return "no";
            }}
        })();
    })();
}

} // end lib_package

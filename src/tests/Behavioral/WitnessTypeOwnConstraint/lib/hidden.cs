namespace go.WitnessTypeOwnConstraint;

partial class lib_package {

public partial interface narrow {
    nint Size();
}

public partial struct pile<S, SΔnarrow>
    where SΔnarrow : struct, narrowΔshape<S>
{
    public slice<S> ΔS;
}

internal static partial nint /*n*/ Total⁔<S, SΔnarrow>(/*this*/ ref pile<S, SΔnarrow> p)
    where SΔnarrow : struct, narrowΔshape<S>
{
    nint n = default;

    foreach (var (_, x) in range(p.ΔS)) {
        n += SΔnarrow.Size(x);
    }
    return n;
}

public static ж<pile<S, SΔnarrow>> Pile<S, SΔBoth, SΔnarrow>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔnarrow : struct, narrowΔshape<S>
{
    var s = sʗp.slice();

    return Ꮡ(new pile<S, SΔnarrow>(s));
}

public partial interface stack_S /*dyn*/ {
    nint Size();
}

public partial struct stack<S, SΔstack_S>
    where SΔstack_S : struct, stack_SΔshape<S>
{
    internal slice<S> s;
}

internal static partial nint /*n*/ Total⁔<S, SΔstack_S>(/*this*/ ref stack<S, SΔstack_S> p)
    where SΔstack_S : struct, stack_SΔshape<S>
{
    nint n = default;

    foreach (var (_, x) in range(p.s)) {
        n += SΔstack_S.Size(x);
    }
    return n;
}

public static ж<stack<S, SΔstack_S>> Stack<S, SΔBoth, SΔstack_S>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔstack_S : struct, stack_SΔshape<S>
{
    var s = sʗp.slice();

    return Ꮡ(new stack<S, SΔstack_S>(s));
}

public partial interface heap_S /*dyn*/ {
    @string Label();
}

partial struct heap<S, SΔheap_S>
    where SΔheap_S : struct, heap_SΔshape<S>
{
    internal slice<S> s;
}

internal static partial @string /*r*/ all⁔<S, SΔheap_S>(/*this*/ heap<S, SΔheap_S> p)
    where SΔheap_S : struct, heap_SΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(p.s)) {
        r += SΔheap_S.Label(x);
    }
    return r;
}

public static (@string, any) Heap<S, SΔBoth, SΔheap_S>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔheap_S : struct, heap_SΔshape<S>
{
    var s = sʗp.slice();

    var h = new heap<S, SΔheap_S>(s);
    return (h.all(), h);
}

public static bool IsHeap<S, SΔBoth, SΔheap_S>(any x)
    where SΔBoth : struct, BothΔshape<S>
    where SΔheap_S : struct, heap_SΔshape<S>
{
    var (_, ok) = x._<heap<S, SΔheap_S>>(ᐧ);
    return ok;
}

partial struct Yard<S, SΔBoth, SΔnarrow>
    where SΔBoth : struct, BothΔshape<S>
    where SΔnarrow : struct, narrowΔshape<S>
{
    internal pile<S, SΔnarrow> p;
}

public static Yard<S, SΔBoth, SΔnarrow> NewYard<S, SΔBoth, SΔnarrow>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔnarrow : struct, narrowΔshape<S>
{
    var s = sʗp.slice();

    return new Yard<S, SΔBoth, SΔnarrow>(new pile<S, SΔnarrow>(s));
}

internal static nint Total⁔<S, SΔBoth, SΔnarrow>(/*this*/ Yard<S, SΔBoth, SΔnarrow> y)
    where SΔBoth : struct, BothΔshape<S>
    where SΔnarrow : struct, narrowΔshape<S>
{ return y.p.Total(); }

} // end lib_package

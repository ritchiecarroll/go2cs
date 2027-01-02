namespace go.WitnessEveryParameter;

using fmt = fmt_package;
using lib = go.WitnessEveryParameter.across.lib_package;
using low = go.WitnessEveryParameter.across.low_package;
using go.WitnessEveryParameter.across;

partial class across_package {

partial struct node {
    internal nint v;
    internal ж<node> next;
}

internal static ж<node> Next⁔(/*this*/ ref node n) { return n.next; }

internal static ж<node> Link⁔(/*this*/ ж<node> Ꮡn, ж<node> m) {
    ref var n = ref Ꮡn.DerefOrNull();

    n.next = m;
    return Ꮡn;
}

partial struct gen<K> {
    internal K k;
    internal ж<gen<K>> next;
}

internal static ж<gen<K>> Next⁔<K>(/*this*/ ref gen<K> n) { return n.next; }

internal static ж<gen<K>> Link⁔<K>(/*this*/ ж<gen<K>> Ꮡn, ж<gen<K>> m) {
    ref var n = ref Ꮡn.DerefOrNull();

    n.next = m;
    return Ꮡn;
}

partial struct @base {
    internal ж<outer> next;
}
partial struct outer {
    /*embed*/ internal @base @base;
    internal @string s;
}

internal static ж<outer> Next⁔(/*this*/ ref @base b) { return b.next; }

internal static ж<outer> Link⁔(/*this*/ ж<outer> Ꮡo, ж<outer> m) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.next = m;
    return Ꮡo;
}

internal static partial ж<T> /*out*/ reverse<T, PTΔLinked>(ж<T> Ꮡp)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
{
    ж<T> @out = builtin.GoZero<ж<T>>();
    ref var p = ref Ꮡp.DerefOrNull();

    while (Ꮡp != nil) {
        var next = PTΔLinked.Next(Ꮡp);
        PTΔLinked.Link(Ꮡp, @out);
        (@out, Ꮡp) = (Ꮡp, next); p = ref Ꮡp.DerefOrNull();
    }
    return @out;
}

public static void Run() {
    var l = Ꮡ(new node(1, Ꮡ(new node(2, Ꮡ(new node(3, nil))))));
    fmt.Println(lib.Count<node, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>>(l), lib.Last<node, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>>(l).v);
    var r = reverse<node, nodeжlowꓸLinkedΔshape>(l);
    var evalᴛ1 = lib.Count<node, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>>(r);
    fmt.Println(r.v, r.next.v, evalᴛ1);
    var c = lib.Chain<node, lib.lowꓸLinkedΔshapeDyn<ж<node>, node, ж<node>>>(4);
    fmt.Println(lib.Count<node, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>>(c));
    lib.Stack<node, lib.lowꓸLinkedΔshapeDyn<ж<node>, node, ж<node>>, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>> s = default;
    s.Push(Ꮡ(new node(v: 5)));
    s.Push(Ꮡ(new node(v: 6)));
    var evalᴛ2 = s.Len();
    var evalᴛ3 = s.Pop();
    var evalᴛ4 = s.Len();
    fmt.Println(evalᴛ2, evalᴛ3.v, evalᴛ4);
    s.Walk([GoFunc("Run.func1")] (ж<node> n) => {
        fmt.Println("walk", n.v);
    });
    var g = lib.Chain<gen<@string>, lib.lowꓸLinkedΔshapeDyn<ж<gen<@string>>, gen<@string>, ж<gen<@string>>>>(2);
    g.k = "k";
    var evalᴛ5 = lib.Count<gen<@string>, lib.Count_PTΔshapeDyn<ж<gen<@string>>, gen<@string>, ж<gen<@string>>>>(g);
    var evalᴛ6 = lib.Last<gen<@string>, lib.Count_PTΔshapeDyn<ж<gen<@string>>, gen<@string>, ж<gen<@string>>>>(g);
    fmt.Println(evalᴛ5, g.k, evalᴛ6 == g.next);
    var o = lib.Chain<outer, lib.lowꓸLinkedΔshapeDyn<ж<outer>, outer, ж<outer>>>(3);
    o.s = "o";
    fmt.Println(lib.Count<outer, lib.Count_PTΔshapeDyn<ж<outer>, outer, ж<outer>>>(o), reverse<outer, outerжlowꓸLinkedΔshape>(o) != o, lib.Count<outer, lib.Count_PTΔshapeDyn<ж<outer>, outer, ж<outer>>>(o));
    func([GoFunc("Run.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func2.1")] () => {
            fmt.Println(recover() != nil);
        }, ref ᒐ);
        lib.Last<node, lib.Count_PTΔshapeDyn<ж<node>, node, ж<node>>>(nil);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end across_package

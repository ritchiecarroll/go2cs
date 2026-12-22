namespace go;

using fmt = fmt_package;
using seq = InferredInterfaceArgument.seq_package;
using InferredInterfaceArgument;

partial class main_package {

partial interface lister<E> {
    slice<E> List();
}

partial struct box<E> {
    internal slice<E> items;
}

internal static slice<E> List<E>(this ref box<E> b) { return b.items; }

partial struct words {
    internal slice<@string> items;
}

internal static slice<@string> List(this ref words w) { return w.items; }

partial struct pair {
    internal nint a, b;
}

internal static slice<nint> List(this pair p) { return [p.a, p.b]; }

partial struct names /*[]@string*/;

internal static slice<@string> List(this names n) { return n; }

internal static partial nint count<E>(lister<E> l) { return len(l.List()); }

internal static partial E first<E>(lister<E> l, E fallback) {
    fallback = fallback.ΔCopy();

    return append(l.List(), fallback.ΔCopy())[0].ΔCopy();
}

internal static partial bool same<E>(lister<E> a, lister<E> b) {
    var (x, y) = (a.List(), b.List());
    return len(x) == len(y) && len(x) > 0 && AreEqual(x[0], y[0]);
}

internal static (nint, nint) again<E>(lister<E> l, params variadic<E> moreʗp) {
    var more = moreʗp.slice();

    return (count(l), count(new boxжlister<E>(Ꮡ(new box<E>(more)))));
}

internal static nint /*n*/ total<E>(params variadic<lister<E>> lsʗp) {
    nint n = default;
    var ls = lsʗp.sslice();

    foreach (var (_, l) in range(ls)) {
        n += count(l);
    }
    return n;
}

partial struct index<K, V> {
    internal map<K, slice<V>> m;
}

internal static partial void put<K, V>(this ref index<K, V> x, K k, lister<V> l) {
    k = k.ΔCopy();

    var evalᴛ1 = l.List();
    x.m[k] = appendꓸꓸꓸ(x.m[k], evalᴛ1);
}

internal static partial void show<E>(lister<E> l) { fmt.Println("deferred", l.List()); }

partial struct cycle {
    internal nint n;
}

internal static (@string, bool) Next(this ref cycle c) {
    c.n--;
    return (fmt.Sprint("n", c.n), c.n >= 0);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string noneˢ = "none"u8;

internal static void main() { GoFrame ᒐ = default; try {
    var b = Ꮡ(new box<nint>([1, 2, 3]));
    var w = Ꮡ(new words(["a", "b"]));
    ref var p = ref heap<pair>(new pair(4, 5), out var Ꮡp);

    fmt.Println(count(new boxжlister<nint>(b)), count(new wordsжlister(w)), count(p), count(new names(new @string[]{"x"}.slice())), count(new pairжlister(Ꮡp)));
    fmt.Println(count(new boxжlister<@string>(Ꮡ(new box<@string>(["y"])))), count(new wordsжlister(Ꮡ(new words()))), count<nint>(new boxжlister<nint>(b)));
    fmt.Println(first(new boxжlister<nint>(b), 9), first(new wordsжlister(Ꮡ(new words())), noneˢ), first(p, 9), first(new boxжlister<bool>(Ꮡ(new box<bool>())), true));
    fmt.Println(same(new boxжlister<nint>(b), p), same(p, new pair(4, 0)), same(new wordsжlister(w), new names(new @string[]{"a", "c"}.slice())));
    var (ᴛ1, ᴛ2) = again(new boxжlister<nint>(b), 7, 8);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(total(new boxжlister<nint>(b), p, (lister<nint>)p), total<@string>(new wordsжlister(w), new names(new @string[]{"q"}.slice())));

    var x = Ꮡ(new index<@string, nint>(new map<@string, slice<nint>>{}));
    x.put((@string)"k", new boxжlister<nint>(b));
    x.put((@string)"k", p);
    fmt.Println(x.m);

    defer(show, new boxжlister<nint>(b), ref ᒐ);
    b.items[0] = 100;
    fmt.Println(first(new boxжlister<nint>(b), 9));

    var c = Ꮡ(new seq.Counter(End: 3));
    fmt.Println(seq.Collect(new seq_CounterжSource(c)), c.At);
    fmt.Println(seq.Collect(new cycleжSource(Ꮡ(new cycle(2)))), seq.Chain(new seq_CounterжSource(Ꮡ(new seq.Counter(End: 2))), new seq_CounterжSource(c), new seq_CounterжSource(Ꮡ(new seq.Counter(At: 7, End: 9)))));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

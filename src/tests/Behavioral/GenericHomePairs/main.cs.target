namespace go;

using fmt = fmt_package;
using lib = GenericHomePairs.lib_package;
using GenericHomePairs;

partial class main_package {

partial struct mul {
}

internal static nint Merge(this mul _, nint a, nint b) { return a * 10 + b; }

partial struct longer<S>
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{
    internal ж<nint> calls;
}

internal static S Merge<S>(this longer<S> l, S a, S b)
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{
    if (l.calls != nil) {
        l.calls.Value++;
    }
    if (len(b) > len(a)) {
        return b;
    }
    return a;
}

internal static E reduceWith<E>(params variadic<E> esʗp) {
    var es = esʗp;

    return lib.Reduce<lib.Last<E>, E, lib.MergerΔshapeOf<lib.Last<E>, E>>(es.ꓸꓸꓸ);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string defˢ = "def"u8;

internal static partial void main() {
    fmt.Println(lib.Reduce<lib.Add, nint, lib.MergerΔshapeOf<lib.Add, nint>>(1, 2, 3), lib.Reduce<mul, nint, lib.MergerΔshapeDyn<mul, nint>>(1, 2, 3));
    fmt.Println(lib.Reduce<lib.Pick, ж<lib.Node>, lib.MergerΔshapeOf<lib.Pick, ж<lib.Node>>>(Ꮡ(new lib.Node(ID: 4)), Ꮡ(new lib.Node(ID: 9)), Ꮡ(new lib.Node(ID: 2))).ID);
    fmt.Println(lib.Call(new lib.Tag<nint>(ΔK: 7)), lib.Call(new lib.Tag<@string>(ΔK: "s")), lib.Call<CounterжPlainᴾ>(Ꮡ(new lib.Counter(N: 3))));
    fmt.Println(lib.Reduce<lib.Last<@string>, @string, lib.MergerΔshapeOf<lib.Last<@string>, @string>>((@string)"a", (@string)"b"), reduceWith(1.5D, 2.5D));
    fmt.Println(lib.Reduce<lib.Flip<nint, mul, lib.MergerΔshapeDyn<mul, nint>>, nint, lib.MergerΔshapeOf<lib.Flip<nint, mul, lib.MergerΔshapeDyn<mul, nint>>, nint>>(1, 2, 3));
    fmt.Println(lib.Reduce<longer<@string>, @string, lib.MergerΔshapeDyn<longer<@string>, @string>>((@string)"ab", (@string)"c", defˢ), lib.Reduce<lib.Flip<@string, longer<@string>, lib.MergerΔshapeDyn<longer<@string>, @string>>, @string, lib.MergerΔshapeOf<lib.Flip<@string, longer<@string>, lib.MergerΔshapeDyn<longer<@string>, @string>>, @string>>((@string)"ab", (@string)"cd"));
    fmt.Println(lib.Reduce<lib.Maps<@string, nint>, map<@string, nint>, lib.MergerΔshapeDyn<lib.Maps<@string, nint>, map<@string, nint>>>(new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 2, ["b"] = 3}));
    fmt.Println(lib.Index<lib.Pair<nint, @string>, @string, nint, lib.KeyedΔshapeOf<lib.Pair<nint, @string>, @string, nint>>(new lib.Pair<nint, @string>(ΔV: 1, ΔK: "a"), new lib.Pair<nint, @string>(ΔV: 2, ΔK: "b")));
    fmt.Println(lib.All<lib.Seq<nint>, nint>(slice<nint>([3, 4])), lib.All<lib.Words, @string>(slice<@string>(["x", "y"])));
    fmt.Println(lib.All<lib.Named<bool>, bool>(new lib.Named<bool>(Seq: new lib.Seq<bool>(new bool[]{true}.slice()))));
    fmt.Println(lib.Title<lib.Seq<nint>, nint>(new lib.Seq<nint>(new nint[]{1, 2}.slice())));

    lib.Plain p = new lib_TagᴠPlain<nint>(new lib.Tag<nint>(ΔK: 1));
    var (_, isTag) = p._<lib.Tag<nint>>(ᐧ);
    fmt.Println(isTag, AreEqual(p, ((lib.Plain)new lib_TagᴠPlain<nint>(new lib.Tag<nint>(ΔK: 1)))), p.Name());
    lib.Merger<nint> m = new lib.Add();
    fmt.Printf("%T %T %d\n"u8, p, m, m.Merge(4, 5));
    lib.Lister<@string> l = new lib.Words(new @string[]{"w"}.slice());
    fmt.Printf("%T %v\n"u8, l, l.At(0));
}

} // end main_package

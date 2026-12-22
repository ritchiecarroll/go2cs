namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct Names /*[]@string*/;

partial struct Names2 /*[]nint*/;

partial struct Table /*map[@string, nint]*/;

partial struct Shapes /*[]global::go.fmt_package.Stringer*/;

/*[2]*/ partial struct Grids /*[]array<nint>*/;

internal static S one<S, E>(E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return S.Wrap(slice<E>([e.ΔCopy()])); }

internal static slice<S> groups<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    slice<S> @out = default;
    var seen = new map<E, nint>{};
    foreach (var i in range(len(s))) {
        var (at, ok) = seen[s[i], ꟷ]; if (ok) {
            @out[at] = append(@out[at], s[i].ΔCopy());
        } else {
            seen[s[i]] = len(@out);
            @out = append(@out, S.Wrap(slice<E>([s[i].ΔCopy()])));
        }
    }
    return @out;
}

internal static S empty<S, E>()
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return S.Wrap(slice<E>([])); }

internal static S keyed<S, E>(E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return S.Wrap(new golib.SparseArray<E>{[2] = e.ΔCopy(), [3] = e.ΔCopy(), [0] = e.ΔCopy()}.slice()); }

internal static slice<S> nested<S, E>(E a, E b)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return [S.Wrap(slice<E>([a.ΔCopy()])), S.Wrap(slice<E>([a.ΔCopy(), b.ΔCopy()])), S.Wrap(slice<E>([]))]; }

internal static map<@string, S> byKey<S, E>(E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return new map<@string, S>{["a"] = S.Wrap(slice<E>([e.ΔCopy()]))}; }

internal static ж<S> ptr<S, E>(E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return Ꮡ(S.Wrap(slice<E>([e.ΔCopy(), e.ΔCopy()]))); }

internal static S ints<S>()
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{ return S.Wrap(slice<nint>([1, 2, 3])); }

internal static M table<M, V>(V v)
    where M : /* ~map[string]V */ IMap<@string, V>, ISupportMake<M>, new()
{ return builtin.MapToType<M, @string, V>(new map<@string, V>{["a"u8] = v.ΔCopy(), ["b"u8] = v.ΔCopy()}); }

internal static M noTable<M, K, V>()
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return make<M>(); }

internal static slice<M> tables<M, V>(V v)
    where M : /* ~map[string]V */ IMap<@string, V>, ISupportMake<M>, new()
{ return [builtin.MapToType<M, @string, V>(new map<@string, V>{["n"u8] = v.ΔCopy()}), make<M>()]; }

internal static M lines<M, S, E>(E a, E b)
    where M : /* ~map[string]S */ IMap<@string, S>, ISupportMake<M>, new()
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return builtin.MapToType<M, @string, S>(new map<@string, S>{
        ["one"u8] = S.Wrap(slice<E>([a.ΔCopy()])),
        ["two"u8] = S.Wrap(slice<E>([a.ΔCopy(), b.ΔCopy()]))});
}

partial struct Dot {
    internal nint id;
}

public static @string String(this Dot d) { return fmt.Sprint("dot", d.id); }

partial struct Ring {
    internal nint id;
}

public static @string String(this ref Ring r) { return fmt.Sprint("ring", r.id); }

internal static (S, M, A) shapes<S, M, A>(Dot d, ж<Ring> r)
    where S : /* ~[]fmt.Stringer */ ISlice<fmt.Stringer>, ISupportMake<S>, ISliceWrap<S, fmt.Stringer>, new()
    where M : /* ~map[int]fmt.Stringer */ IMap<nint, fmt.Stringer>, ISupportMake<M>, new()
    where A : /* ~[]any */ ISlice<any>, ISupportMake<A>, ISliceWrap<A, any>, new()
{
    return (S.Wrap(slice<fmt.Stringer>([d, new RingжStringer(r), default])), builtin.MapToType<M, nint, fmt.Stringer>(new map<nint, fmt.Stringer>{[1] = d, [2] = new RingжStringer(r)}), A.Wrap(slice<any>([(nint)1, (@string)"s"u8, d, default])));
}

internal static S funcs<S>(nint n)
    where S : /* ~[]func(int) int */ ISlice<Func<nint, nint>>, ISupportMake<S>, ISliceWrap<S, Func<nint, nint>>, new()
{
    return S.Wrap(new Func<nint, nint>[]{
        [GoFunc("funcs[...].func1")] (nint x) => x + n,
        @double}.slice());
}

internal static nint @double(nint x) { return 2 * x; }

internal static S grids<S>()
    where S : /* ~[][2]int */ ISlice<array<nint>>, ISupportMake<S>, ISliceWrap<S, array<nint>>, new()
{ return S.Wrap(new array<nint>[]{array<nint>([1, 2]), array<nint>(2, [3])}.slice()); }

internal static nint total<S>(params ꓸꓸꓸnint xsʗp)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(appendꓸꓸꓸ<S, nint>(S.Wrap(slice<nint>([100])), xs))) {
        t += x;
    }
    return t;
}

internal static (S, M) bytesOf<S, M>(byte a, byte b)
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
    where M : /* ~map[string]uint8 */ IMap<@string, uint8>, ISupportMake<M>, new()
{
    return (S.Wrap(slice<byte>([(byte)(a + b), (byte)(a * b)])), builtin.MapToType<M, @string, uint8>(new map<@string, uint8>{["sum"u8] = (byte)(a + b)}));
}

internal static (M, S) made<M, S>()
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    var m = make<M>();
    m["made"u8] = 1;
    return (m, make<S>(0));
}

internal static partial void main() {
    fmt.Printf("%T %v\n"u8, one<Names, @string>((@string)"x"), one<Names, @string>((@string)"x"));
    fmt.Println(groups<slice<nint>, nint>(slice<nint>([1, 2, 1, 3, 2])), groups<Names, @string>(new Names(new @string[]{"a", "b", "a"}.slice())));
    fmt.Println(empty<slice<nint>, nint>() == nil, empty<Names, @string>() == nil, len(empty<Names, @string>()));
    fmt.Println(keyed<slice<nint>, nint>(7), len(keyed<Names, @string>((@string)"k")));
    fmt.Println(nested<Names, @string>((@string)"p", (@string)"q"), nested<slice<nint>, nint>(1, 2)[2] == nil);
    var evalᴛ1 = byKey<Names, @string>((@string)"z");
    var evalᴛ2 = ptr<Names, @string>((@string)"w");
    var evalᴛ3 = ints<slice<nint>>();
    fmt.Println(evalᴛ1, evalᴛ2.ValueSlot, evalᴛ3);
    fmt.Printf("%T %v %v\n"u8, table<Table, nint>(1), table<Table, nint>(1), table<map<@string, bool>, bool>(true));
    var m = noTable<Table, @string, nint>();
    m["k"] = 5;
    fmt.Println(m, noTable<map<nint, nint>, nint, nint>() == nil);
    fmt.Println(tables<Table, nint>(4), tables<Table, nint>(4)[1] == nil);
    fmt.Println(lines<map<@string, Names>, Names, @string>((@string)"p", (@string)"q"));
    var (s, sm, a) = shapes<Shapes, map<nint, fmt.Stringer>, slice<any>>(new Dot(1), Ꮡ(new Ring(2)));
    fmt.Println(s[0].String(), s[1].String(), s[2] == nil, sm[1].String(), sm[2].String(), a);
    fmt.Println(funcs<slice<Func<nint, nint>>>(10)[0](1), funcs<slice<Func<nint, nint>>>(0)[1](21));
    fmt.Println(grids<Grids>(), len(grids<Grids>()[1]), total<slice<nint>>(1, 2));
    var (bs, bm) = bytesOf<slice<byte>, map<@string, uint8>>(200, 100);
    fmt.Println(bs, bm);
    var (mm, ms) = made<Table, Names2>();
    fmt.Println(mm, ms == nil, len(ms));
}

} // end main_package

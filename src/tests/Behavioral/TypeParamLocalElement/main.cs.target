namespace go;

using fmt = fmt_package;
using sort = sort_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

partial interface Shape {
    @string Name();
}

partial struct Dot {
    internal nint id;
}

public static @string Name(this Dot d) { return fmt.Sprint("dot", d.id); }

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

partial struct Dots /*[]Dot*/;

partial struct Index /*map[Key, Dot]*/;

partial struct Key {
    internal nint x, y;
}

internal static partial slice<@string> names<S>(S shapes)
    where S : /* ~[]go2cs/TypeParamLocalElement.Shape */ ISlice<Shape>, ISupportMake<S>, ISliceWrap<S, Shape>, new()
{
    slice<@string> @out = default;
    foreach (var (_, s) in range(shapes)) {
        @out = append(@out, s.Name());
    }
    return @out;
}

internal static S last<S>(S dots)
    where S : /* ~[]go2cs/TypeParamLocalElement.Dot */ ISlice<Dot>, ISupportMake<S>, ISliceWrap<S, Dot>, new()
{ return builtin.subslice<S, Dot>(dots, len(dots) - 1); }

internal static nint boxes<S>(S dots)
    where S : /* ~[]*go2cs/TypeParamLocalElement.Dot */ ISlice<ж<Dot>>, ISupportMake<S>, ISliceWrap<S, ж<Dot>>, new()
{
    dots[0].id++;
    return dots[0].id;
}

internal static nint rows<S>(S rows)
    where S : /* ~[][]go2cs/TypeParamLocalElement.Dot */ ISlice<slice<Dot>>, ISupportMake<S>, ISliceWrap<S, slice<Dot>>, new()
{ return len(rows[0]); }

internal static nint pairs<S>(S ps)
    where S : /* ~[]go2cs/TypeParamLocalElement.Pair[string, int] */ ISlice<Pair<@string, nint>>, ISupportMake<S>, ISliceWrap<S, Pair<@string, nint>>, new()
{ return ps[0].Val; }

internal static K open<S, K, V>(S ps)
    where S : /* ~[]go2cs/TypeParamLocalElement.Pair[K, V] */ ISlice<Pair<K, V>>, ISupportMake<S>, ISliceWrap<S, Pair<K, V>>, new()
{ return ps[0].Key.ΔCopy(); }

internal static (Dot, bool) at<M>(M m, Key k)
    where M : /* ~map[go2cs/TypeParamLocalElement.Key]go2cs/TypeParamLocalElement.Dot */ IMap<Key, Dot>, ISupportMake<M>, new()
{
    var (d, ok) = m[k, ꟷ];
    return (d, ok);
}

internal static @string grid<M>(M m)
    where M : /* ~map[[2]int]string */ IMap<array<nint>, @string>, ISupportMake<M>, new()
{ return m[array<nint>([1, 2])]; }

internal static nint lists<M>(M m)
    where M : /* ~map[string][]go2cs/TypeParamLocalElement.Dot */ IMap<@string, slice<Dot>>, ISupportMake<M>, new()
{ return len(m["a"u8]); }

internal static Dot nested<M>(M m)
    where M : /* ~map[string]map[int]go2cs/TypeParamLocalElement.Dot */ IMap<@string, map<nint, Dot>>, ISupportMake<M>, new()
{ return m["a"u8][1]; }

internal static partial slice<@string> funcs<M>(M m)
    where M : /* ~map[string]func(go2cs/TypeParamLocalElement.Dot) []string */ IMap<@string, Func<Dot, slice<@string>>>, ISupportMake<M>, new()
{ return m["f"u8](new Dot(3)); }

internal static (time.Duration, nint) foreign<S, M>(S s, M m)
    where S : /* ~[]time.Duration */ ISlice<time.Duration>, ISupportMake<S>, ISliceWrap<S, time.Duration>, new()
    where M : /* ~map[time.Month]*strings.Builder */ IMap<time.Month, ж<strings.Builder>>, ISupportMake<M>, new()
{
    return (s[0], m[time.May].Len());
}

internal static Dot feed<C>(C c)
    where C : /* ~chan go2cs/TypeParamLocalElement.Dot */ IChannel<Dot>, ISupportMake<C>, new()
{
    c.Send(new Dot(8));
    return c.Receive();
}

internal static slice<@string> keys<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
    where K : /* ~string */ IByteSeq<K, byte>, IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    slice<@string> @out = default;
    foreach (var (k, _) in m) {
        @out = append(@out, k.ToGoString());
    }
    sort.Strings(@out);
    return @out;
}

internal static void main() {
    fmt.Println(names(slice<Shape>([new Dot(1), new Dot(2)])), last(new Dots(new Dot[]{new(1), new(2)}.slice())), boxes(slice<ж<Dot>>([Ꮡ(new Dot(4))])), rows(slice<slice<Dot>>([[new(1), new(2)]])));
    fmt.Println(pairs(slice<Pair<@string, nint>>([new("a", 5)])), open<slice<Pair<@string, nint>>, @string, nint>(slice<Pair<@string, nint>>([new("k", 6)])));
    var (ᴛ1, ᴛ2) = at(new Index(new map<Key, Dot>{[new(1, 2)] = new(7)}), new Key(1, 2));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(grid(GoReflect.WithMapKeyDims(new map<array<nint>, @string>{[array<nint>([1, 2])] = "g"}, 2)), lists(new map<@string, slice<Dot>>{["a"] = [new(1)]}), nested(new map<@string, map<nint, Dot>>{["a"] = new map<nint, Dot>{[1] = new(9)}}));
    fmt.Println(funcs(new map<@string, Func<Dot, slice<@string>>>{["f"] = [GoFunc("main.func1")] (Dot d) => slice<@string>([d.Name()])}));
    var b = Ꮡ(new strings.Builder());
    b.WriteString("abc");
    var (ᴛ3, ᴛ4) = foreign(slice<time.Duration>([time.Second]), new map<time.Month, ж<strings.Builder>>{[time.May] = b});
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(feed(new channel<Dot>(1)), keys<map<@string, nint>, @string, nint>(new map<@string, nint>{["b"] = 1, ["a"] = 2}));
}

} // end main_package

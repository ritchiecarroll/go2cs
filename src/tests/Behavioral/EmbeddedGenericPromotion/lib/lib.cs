namespace go.EmbeddedGenericPromotion;

using fmt = fmt_package;
using sync = sync_package;

partial class lib_package {

partial struct Indexer<T> {
    internal slice<T> items;
    internal @string ns;
    public @string Label;
}

public static Indexer<T> New<T>(@string ns, params variadic<T> itemsʗp) {
    var items = itemsʗp.slice();

    return new Indexer<T>(items: items, ns: ns, Label: "label:"u8 + ns);
}

internal static void Add⁔<T>(/*this*/ ref Indexer<T> r, T v) { r.items = append(r.items, v.ΔCopy()); }

internal static (slice<T> ret, error err) List⁔<T>(/*this*/ Indexer<T> r, @string prefix) { return (r.items, default); }

internal static (T, error) Get⁔<T>(/*this*/ Indexer<T> r, nint i) {
    if (i < len(r.items)) {
        return (r.items[i].ΔCopy(), default);
    }
    T zero = builtin.GoZero<T>();
    return (zero, fmt.Errorf("%s: no item %d"u8, r.ns, i));
}

partial interface Object {
    @string Kind();
}

partial struct Kinds<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<T> items;
}

public static Kinds<T, TΔObject> NewKinds<T, TΔObject>(params variadic<T> itemsʗp)
    where TΔObject : struct, ObjectΔshape<T>
{
    var items = itemsʗp.slice();

    return new Kinds<T, TΔObject>(items: items);
}

internal static partial slice<@string> KindNames⁔<T, TΔObject>(/*this*/ Kinds<T, TΔObject> k)
    where TΔObject : struct, ObjectΔshape<T>
{
    var @out = new slice<@string>(len(k.items));
    foreach (var (i, item) in range(k.items)) {
        @out[i] = TΔObject.Kind(item);
    }
    return @out;
}

partial struct Guard {
    /*embed*/ public sync_package.RWMutex RWMutex;
}

partial struct Box {
    public @string S;
}

internal static ж<@string> last;

internal static @string Decode⁔(/*this*/ ж<Box> Ꮡb) {
    last = Ꮡb.ᏑS;
    return "Box "u8 + last.Value;
}

partial struct Val {
    public @string S;
}

internal static @string Encode⁔(/*this*/ Val v) { return "Val "u8 + v.S; }

} // end lib_package

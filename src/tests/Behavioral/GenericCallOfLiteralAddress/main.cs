namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;

partial class main_package {

partial interface structPtr<T> {
    //  Type constraints: *T
    // Derived operators: none
}

partial struct ListOptions {
    public nint Page; /*`url:"page"`*/
}

internal static @string addOptions<T>(@string path, ж<T> opts)
    /* where P : *T (erased: P renders as ж<T>) */
{
    if (opts == nil) {
        return path;
    }

    var value = reflect.ValueOf(opts.OrTypedNil()).Elem();
    var parts = slice<@string>([]);

    foreach (var i in range(value.NumField())) {
        parts = append(parts, fmt.Sprintf("%s=%v"u8, value.Type().Field(i).Tag.Get("url"), value.Field(i)));
    }

    return path + "?"u8 + strings.Join(parts, "&");
}

partial struct Box<T> {
    public T Value;
}

internal static Box<T> box<T>(T value) { return new Box<T>(value.ΔCopy()); }

internal static @string count<T>(params variadic<ж<T>> allʗp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var all = allʗp.slice();

    return fmt.Sprintf("%d of %T"u8, len(all), all);
}

internal static @string both<T, U>(ж<T> Ꮡfirst, U second)
    /* where P : *T (erased: P renders as ж<T>) */
{
    second = second.ΔCopy();
    ref var first = ref Ꮡfirst.DerefOrNull();

    return fmt.Sprintf("%+v %+v"u8, (first.ΔCopy()).OrTypedNilOf(), (second).OrTypedNilOf());
}

internal static void set<T>(ж<T> Ꮡtarget, T value)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var target = ref Ꮡtarget.DerefOrNull();

    target = value.ΔCopy();
}

partial struct client {
    internal @string @base;
}

internal partial struct list_type /*dyn*/ {
    public @string Owner; /*`url:"owner"`*/
    public nint Limit; /*`url:"limit"`*/
}

internal static @string list(this client c, @string owner) {
    return addOptions<list_type>(c.@base + "/"u8 + owner, Ꮡ(new list_type(Owner: owner, Limit: 5)));
}

internal static any same() {
    return Ꮡ(new list_type("other", 6));
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

partial interface number<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

partial struct pair {
    public array<nint> A = new(2);
    public nint N;
}

internal partial struct narrow_type<T> /*dyn*/ {
    public T V;
}

internal static T narrow<T>(T v)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (~id(Ꮡ(new narrow_type<T>(v)))).V; }

internal static T narrowValue<T>(T v)
    where T : /* number */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return id(new narrow_type<T>(v)).V; }

internal static partial (T, T, T) wide<T>(T v, Action<ж<T>> mutate) {
    var p = id(Ꮡ(new narrow_type<T>(v.ΔCopy())));
    ref var d = ref heap<narrow_type<T>>(id(p.Value), out var Ꮡd);
    mutate(Ꮡd.of(narrow_type<T>.ᏑV));
    ref var c = ref heap<narrow_type<T>>(p.Value.ΔClone(), out var Ꮡc);
    mutate(Ꮡc.of(narrow_type<T>.ᏑV));

    return ((~p).V.ΔCopy(), d.V.ΔCopy(), c.V.ΔCopy());
}

internal static partial (T, T) wideValue<T>(T v, Action<ж<T>> mutate)
    where T : /* pair | int */ new()
{
    var s = id(new narrow_type<T>(v.ΔCopy()));
    ref var d = ref heap<narrow_type<T>>(id(s), out var Ꮡd);
    mutate(Ꮡd.of(narrow_type<T>.ᏑV));

    return (s.V.ΔCopy(), d.V.ΔCopy());
}

internal partial struct wideFirst_v<T> /*dyn*/ {
    public T W;
}

internal static partial (T, T) wideFirst<T>(T v, Action<ж<T>> mutate) {
    var s = id(new wideFirst_v<T>(v.ΔCopy()));
    ref var d = ref heap<wideFirst_v<T>>(s.ΔClone(), out var Ꮡd);
    mutate(Ꮡd.of(wideFirst_v<T>.ᏑW));

    return (s.W.ΔCopy(), d.W.ΔCopy());
}

internal static T narrowSecond<T>(T v)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var s = id(new wideFirst_v<T>(v));
    var d = s;
    d.W++;

    return s.W + d.W;
}

internal partial struct keyFirst_type<K, V> /*dyn*/ {
    public K Key;
    public V Value;
}

internal static partial @string keyFirst<K, V, Vᴀ>(K k, V v, Action<ж<V>> mutate)
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where Vᴀ : IGoArrayDims
{
    var p = id(Ꮡ(new keyFirst_type<K, V>(k, v.ΔCopy())));
    ref var d = ref heap<keyFirst_type<K, V>>(p.Value.ΔClone(), out var Ꮡd);
    mutate(Ꮡd.of(keyFirst_type<K, V>.ᏑValue));

    return fmt.Sprint((~p).Key, ((~p).Value.ΔCopy()).OrTypedNilOf<V, Vᴀ>(), (d.Value.ΔCopy()).OrTypedNilOf<V, Vᴀ>());
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static partial @string valueFirst<V, K, Vᴀ>(K k, V v, Action<ж<V>> mutate)
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where Vᴀ : IGoArrayDims
{
    var p = id(new keyFirst_type<K, V>(k, v.ΔCopy()));
    ref var d = ref heap<keyFirst_type<K, V>>(id(p), out var Ꮡd);
    mutate(Ꮡd.of(keyFirst_type<K, V>.ᏑValue));

    return fmt.Sprint(p.Key, (p.Value.ΔCopy()).OrTypedNilOf<V, Vᴀ>(), (d.Value.ΔCopy()).OrTypedNilOf<V, Vᴀ>());
}

internal static slice<keyFirst_type<K, V>> entries<K, V>(K k, V v)
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    return [new(k, v.ΔCopy())];
}

partial struct small<T>
    where T : /* number */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T v;
}

internal static T get<T>(this small<T> s)
    where T : /* number */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (~id(Ꮡ(new narrow_type<T>(s.v)))).V; }

partial struct large<V, K>
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    internal K k;
    internal V v;
}

internal partial struct get_type<V> /*dyn*/ {
    public V ΔV;
}

internal static partial (V, V) get<V, K>(this large<V, K> l, Action<ж<V>> mutate)
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    var p = id(Ꮡ(new get_type<V>(l.v.ΔCopy())));
    ref var d = ref heap<get_type<V>>(p.Value.ΔClone(), out var Ꮡd);
    mutate(Ꮡd.of(get_type<V>.ᏑΔV));

    return ((~p).ΔV.ΔCopy(), d.ΔV.ΔCopy());
}

internal static slice<keyFirst_type<K, V>> all<V, K>(this large<V, K> l)
    where K : /* number */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    l = l.ΔClone();

    return append(entries(l.k, l.v), new keyFirst_type<K, V>(l.k, l.v.ΔCopy()));
}

internal static any hold<T>(T v) { return id(new narrow_type<T>(v.ΔCopy())); }

internal static bool held1<T>(any v)
    where T : /* number */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    id(new narrow_type<T>());
    var (_, ok) = v._<narrow_type<T>>(ᐧ);

    return ok;
}

internal partial struct through_type<T> /*dyn*/ {
    public ж<T> Q;
}

internal static T through<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return (~id(Ꮡ(new through_type<T>(p)))).Q.ValueSlot.ΔCopy(); }

internal partial struct plain_type<P> /*dyn*/ {
    public P Q;
}

internal static P plain<P>(P p) { return (~id(Ꮡ(new plain_type<P>(p.ΔCopy())))).Q.ΔCopy(); }

internal static void shared() {
    var Δarray = [GoFunc("shared.func1")] ([GoArrayDims(2)] ж<array<nint>> a) => {
        a.Value[0] = 9;
    };

    fmt.Println(narrow<nint>(1), narrowValue((@string)"s"), narrowSecond<nint>(2), new small<nint>(3).get());
    var (ᴛ1, ᴛ2, ᴛ3) = wide(array<nint>([1, 2]), Δarray);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5) = wideValue(new pair(array<nint>([1, 2]), 3), [GoFunc("shared.func2")] (ж<pair> p) => {
        p.A[0] = 9;
    });
    fmt.Println(ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7) = wideFirst(array<nint>([1, 2]), Δarray);
    fmt.Println(ᴛ6, ᴛ7);
    fmt.Println(keyFirst<@string, array<nint>, ᴀ2>((@string)"k", array<nint>([1, 2]), Δarray), valueFirst<array<nint>, @string, ᴀ2>((@string)"k", array<nint>([1, 2]), Δarray), valueFirst<nint, nint, ᴀnone>(1, 2, [GoFunc("shared.func3")] (ж<nint> nΔ1) => {
        nΔ1.Value++;
    }));

    var l = new large<array<nint>, @string>("k", array<nint>([1, 2]));
    var (ᴛ8, ᴛ9) = l.get(Δarray);
    fmt.Println(ᴛ8, ᴛ9);

    foreach (var (_, vᴛ1) in range(l.all())) {
        var e = vᴛ1.ΔClone();

        var c = e.ΔClone();
        c.Value[1] = 7;
        fmt.Println(e, c);
    }

    fmt.Println(held1<nint>(hold<nint>(1)), held1<@string>(hold<nint>(1)));

    ref var n = ref heap<nint>(5, out var Ꮡn);
    fmt.Println(through<nint>(Ꮡn), plain((@string)"p"));
}

internal partial struct main_type /*dyn*/ {
    public nint A;
}

internal partial struct main_second /*dyn*/ {
    public @string B;
}

internal partial struct main_typeᴛ1_C /*dyn*/ {
    public nint D;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public slice<main_typeᴛ1_C> C;
}

internal partial struct main_typeᴛ2_E /*dyn*/ {
    public bool F;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public map<@string, main_typeᴛ2_E> E;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public nint G;
}

internal partial struct main_typeᴛ4 /*dyn*/ {
    public @string When;
}

internal partial struct main_point /*dyn*/ {
    public nint X, Y;
}

internal static void main() {
    shared();

    fmt.Println(addOptions<ListOptions>("repos", Ꮡ(new ListOptions(Page: 2))));
    fmt.Println(new client("repos").list("go"));

    ж<ListOptions> none = default;
    fmt.Println(addOptions<ListOptions>("none", none));

    var (held, ok) = same()._<ж<list_type>>(ᐧ);
    fmt.Println(addOptions<list_type>("same", held), ok);

    var b = box<ж<main_type>>(Ꮡ(new main_type(1)));
    b.Value.Value.A++;
    fmt.Printf("%T %d\n"u8, b, (~b.Value).A);

    fmt.Println(count<main_type>(Ꮡ(new main_type(1)), Ꮡ(new main_type(2)), b.Value));
    fmt.Println(both<main_type, main_second>(Ꮡ(new main_type(1)), new main_second("b")));
    fmt.Println(both<main_typeᴛ1, slice<main_second>>(Ꮡ(new main_typeᴛ1()), slice<main_second>([new("b")])));
    fmt.Println(both<main_typeᴛ2, ж<slice<main_typeᴛ3>>>((Ꮡ(new main_typeᴛ2())), Ꮡ(slice<main_typeᴛ3>([new(7)]))));

    [GoFunc("main.func1")] @string late() => addOptions<main_typeᴛ4>("late", Ꮡ(new main_typeᴛ4("now")));
    fmt.Println(late());

    ref var point = ref heap<main_point>(new main_point(1, 2), out var Ꮡpoint);
    set(Ꮡpoint, new main_point(3, 4));
    fmt.Println(point);
}

} // end main_package

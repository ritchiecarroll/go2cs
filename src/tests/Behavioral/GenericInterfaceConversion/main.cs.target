namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface footer {
    nint foo();
}
partial interface Tagged<T> {
    nint foo();
}
partial interface Pair<K, V> {
    nint foo();
}
partial interface Holder<T> {
    T get();
}
partial interface Keeper<T> {
    T get();
}

partial struct num /*num:nint*/;

internal static nint foo(this num x) { return (nint)x; }
internal static num get(this num x) { return x; }

internal static footer named<T>(Tagged<T> x) { return Taggedᴠfooter<T>.ᐧFrom(x); }
internal partial interface anonymous_R0 /*dyn*/ {
    nint foo();
}

internal static anonymous_R0 anonymous<T>(Tagged<T> x) { return Taggedᴠanonymous_R0<T>.ᐧFrom(x); }
internal static Tagged<T> fromAnonymous<T>(anonymous_R0 x) { return global::go.golib.GoInterfaceConversion.As<Tagged<T>>(x); }
internal static Tagged<T> toGeneric<T>(footer x) { return global::go.golib.GoInterfaceConversion.As<Tagged<T>>(x); }
internal static Keeper<T> sameArguments<T>(Holder<T> x) { return HolderᴠKeeper<T>.ᐧFrom(x); }
internal partial interface anonymousOverT_R0<T> /*dyn*/ {
    T get();
}

internal static anonymousOverT_R0<T> anonymousOverT<T>(Holder<T> x) { return HolderᴠanonymousOverT_R0<T>.ᐧFrom(x); }
internal partial interface fromAnonymousOverT_x<T> /*dyn*/ {
    T get();
}

internal static Holder<T> fromAnonymousOverT<T>(fromAnonymousOverT_x<T> x) { return fromAnonymousOverT_xᴠHolder<T>.ᐧFrom(x); }
internal static Pair<K, V> toPair<K, V>(footer x) { return global::go.golib.GoInterfaceConversion.As<Pair<K, V>>(x); }
internal static footer fromPair<K, V>(Pair<K, V> x) { return Pairᴠfooter<K, V>.ᐧFrom(x); }
internal static Pair<V, K> swapped<K, V>(Pair<K, V> x) { return global::go.golib.GoInterfaceConversion.As<Pair<V, K>>(x); }
internal static (footer, Tagged<T>, error) results<T>(Tagged<T> x, footer y) { return (Taggedᴠfooter<T>.ᐧFrom(x), global::go.golib.GoInterfaceConversion.As<Tagged<T>>(y), default); }

internal partial interface local_inner<T> /*dyn*/ {
    nint foo();
}

internal static footer local<T>(any x) {
    return global::go.golib.GoInterfaceConversion.As<footer>(x._<local_inner<T>>());
}

internal partial interface toLocal_inner<T> /*dyn*/ {
    nint foo();
}

internal static partial nint toLocal<T>(footer x) {
    toLocal_inner<T> l = global::go.golib.GoInterfaceConversion.As<toLocal_inner<T>>(x);
    return l.foo();
}

internal partial interface throughLocal_inner<T> /*dyn*/ {
    T get();
}

internal static partial T throughLocal<T>(Holder<T> x) {
    throughLocal_inner<T> l = global::go.golib.GoInterfaceConversion.As<throughLocal_inner<T>>(x);
    Keeper<T> k = global::go.golib.GoInterfaceConversion.As<Keeper<T>>(l);
    return k.get();
}

partial interface Lister<T> {
    nint Len();
    T At(nint _);
}
partial struct list<T> /*[]T*/;

internal static nint Len<T>(this list<T> l) { return len(l); }
internal static T At<T>(this list<T> l, nint i) { return l[i].ΔCopy(); }

internal partial interface size_x /*dyn*/ {
    nint Len();
}

internal static partial nint size(size_x x) { return x.Len(); }
internal static partial nint total<T>(Lister<T> x) { return size(Listerᴠsize_x<T>.ᐧFrom(x)); }

internal static partial void interfaces() {
    fmt.Println(named<nint>((num)1), anonymous<nint>((num)2), fromAnonymous<nint>((num)3), toGeneric<@string>((num)4));
    fmt.Println(sameArguments<num>((num)5), anonymousOverT<num>((num)6), fromAnonymousOverT<num>((num)7).get());
    fmt.Println(toPair<nint, @string>((num)8), fromPair<nint, @string>((num)9), swapped<nint, @string>((num)10));
    var (ᴛ1, ᴛ2, ᴛ3) = results<bool>((num)11, (num)12);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    fmt.Println(local<nint>((num)13), toLocal<@string>((num)14), throughLocal<num>((num)15));
    fmt.Println(total<nint>(new list<nint>(new nint[]{1, 2, 3}.slice())), total<@string>(new list<@string>(new @string[]{"a"}.slice())));

    fmt.Println(AreEqual(anonymous<nint>((num)2), ((num)2)), AreEqual(toGeneric<nint>((num)4), ((num)4)), swapped<nint, nint>((num)1)._<Pair<nint, nint>, num>());
    fmt.Println(anonymous<nint>(default) == nil, toGeneric<nint>(default) == nil, swapped<nint, bool>(default) == nil);
}

partial interface Value<T> {
    T Get();
}
partial interface Func<A, B> {
    B Apply(A _);
}
partial interface Finder<K, V> {
    (V, bool) Find(K _);
}
partial interface Sizer {
    nint Size();
}

partial struct once<T> {
    internal slice<T> v;
}

internal static slice<T> Get<T>(this once<T> o) { return o.v; }

partial struct cell<T> {
    internal map<@string, T> v;
    internal nint n;
}

internal static map<@string, T> Get<T>(this ref cell<T> c) {
    c.n++;
    return c.v;
}

internal static nint Count<T>(this ref cell<T> c) { return c.n; }

partial struct lens<A> {
    internal nint k;
}

internal static any Apply<A>(this lens<A> l, slice<A> x) { return len(x) * l.k; }

internal delegate B fn<A, B>(A _);

internal static partial slice<B> Apply<A, B>(this fn<A, B> f, slice<A> a) {
    slice<B> r = default;
    foreach (var (_, x) in range(a)) {
        r = append(r, f(x));
    }
    return r;
}

partial struct box<T> {
    internal T v;
}

internal static T Get<T>(this box<T> x) { return x.v.ΔCopy(); }
internal static nint Size<T>(this box<T> x) { return 1; }

partial struct @ref<T> {
    internal T v;
}

internal static T Get<T>(this ref @ref<T> x) { return x.v.ΔCopy(); }
internal static nint Size<T>(this ref @ref<T> x) { return 2; }

partial struct table<K, V> {
    internal map<K, slice<V>> m;
}

internal static (slice<V>, bool) Find<K, V>(this table<K, V> t, K k) {
    var (v, ok) = t.m[k, ꟷ];
    return (v, ok);
}

internal static Value<slice<T>> toSlice<T>(slice<T> v) { return new once<T>(v); }
internal static Value<map<@string, T>> toMap<T>(map<@string, T> v) { return new cellжValue<T>(Ꮡ(new cell<T>(v: v))); }
internal static Func<slice<T>, any> toFunc<T>(nint k) { return new lens<T>(k); }
internal static Func<slice<A>, slice<B>> mapper<A, B>(System.Func<A, B> f) { return new fnᴠFunc<A, B>((f is {} fnᴛ1 ? new fn<A, B>(fnᴛ1) : null)); }
internal static Value<slice<T>> boxed<T>(slice<T> v) { return new box<slice<T>>(v); }
internal static Value<slice<T>> pointed<T>(slice<T> v) { return new refжValue<slice<T>>(Ꮡ(new @ref<slice<T>>(v))); }
internal static (Sizer, Sizer) sizes<T>(slice<T> v) { return (new box<slice<T>>(v), new refжSizer<map<@string, T>>(Ꮡ(new @ref<map<@string, T>>()))); }
internal static Value<Value<T>> nested<T>(T v) { return new box<Value<T>>(new box<T>(v.ΔCopy())); }

internal static Finder<K, slice<V>> find<K, V>(K k, params variadic<V> vʗp) {
    var v = vʗp.slice();
    k = k.ΔCopy();

    return new table<K, V>(new map<K, slice<V>>{[k.ΔCopy()] = v});
}

internal static Value<map<@string, T>> nilCell<T>() {
    ж<cell<T>> p = default;
    return new cellжValue<T>(p);
}

internal partial interface genericTypes_type /*dyn*/ {
    nint Count();
}

internal static partial void genericTypes() {
    fmt.Println(toSlice<nint>(slice<nint>([1, 2])).Get(), toSlice<@string>(slice<@string>(["x"])).Get());
    var m = toMap<nint>(new map<@string, nint>{["k"] = 7});
    fmt.Println(m.Get(), m.Get(), m._<Value<map<@string, nint>>, genericTypes_type>().Count(), nilCell<nint>() == nil);
    fmt.Println(toFunc<@string>(3).Apply(slice<@string>(["a", "b"])));
    fmt.Println(mapper<nint, @string>([GoFunc("genericTypes.func1")] @string (nint i) => fmt.Sprint(i * i)).Apply(slice<nint>([1, 2, 3])));
    fmt.Println(boxed<nint>(slice<nint>([1])).Get(), pointed<@string>(slice<@string>(["j"])).Get(), nested<nint>(5).Get().Get());
    var (a, b) = sizes(slice<nint>([1]));
    fmt.Println(a.Size(), b.Size());
    var (ᴛ4, ᴛ5) = find<@string, nint>((@string)"a", 1, 2).Find((@string)"a");
    fmt.Println(ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7) = find<nint, @string>(1, (@string)"z").Find(2);
    fmt.Println(ᴛ6, ᴛ7);
    var (_, isOnce) = toSlice<nint>(slice<nint>([]))._<once<nint>>(ᐧ);
    var (_, isCell) = m._<ж<cell<nint>>>(ᐧ);
    fmt.Printf("%v %v %T %T\n"u8, isOnce, isCell, m, toSlice<nint>(slice<nint>([])));
}

internal static void main() {
    interfaces();
    genericTypes();
}

} // end main_package

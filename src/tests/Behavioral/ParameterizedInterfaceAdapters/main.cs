namespace go;

using fmt = fmt_package;
using lib = ParameterizedInterfaceAdapters.lib_package;
using ParameterizedInterfaceAdapters;

partial class main_package {

partial interface Option<T> {
    @string Name();
}

partial interface Getter<K, V> {
    V Get();
}

partial interface Named<K> {
    @string Named();
}

partial interface Num<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

partial interface Limited<T, V> 
    where T : /* Num */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new(){
    V Get();
}

partial interface Shown<T, V> 
    where T : fmt.Stringer{
    V Get();
}

partial struct Some<T> {
    internal T v;
}

public static @string Name<T>(this Some<T> _) { return "some"; }
public static T Get<T>(this Some<T> s) { return s.v.ΔCopy(); }

partial struct Vals<T> {
    internal slice<T> vs;
}

public static @string Name<T>(this ref Vals<T> v) { return fmt.Sprint(len(v.vs)); }

public static slice<T> Get<T>(this ref Vals<T> v) {
    v.vs = append(v.vs, @new<T>().ValueSlot);
    return v.vs;
}

partial struct One {
}

public static nint Get(this One _) { return 1; }

partial struct Cnt {
    internal nint n;
}

public static nint Get(this ref Cnt c) {
    c.n++;
    return c.n;
}

public delegate T Fn<T>();

public static partial T Get<T>(this Fn<T> f) { return f(); }
public static @string Name<T>(this Fn<T> f) { return "fn"; }

partial struct id /*num:nint*/;

internal static @string String(this id i) { return fmt.Sprint("id", (nint)i); }

internal static Option<T> someInt<T>() { return new SomeᴠOption<nint, T>(new Some<nint>(3)); }
internal static Option<T> someStr<T>() { return new SomeᴠOption<@string, T>(new Some<@string>("s")); }
internal static Option<T> someT<T>(T v) { return new SomeᴠOption<T, T>(new Some<T>(v.ΔCopy())); }
internal static Option<slice<T>> someTs<T>(T v) { return new SomeᴠOption<map<@string, T>, slice<T>>(new Some<map<@string, T>>()); }
internal static Option<T> valsInt<T>() { return new ValsжOption<nint, T>(Ꮡ(new Vals<nint>())); }
internal static Option<T> fnInt<T>() { return new FnᴠOption<nint, T>(new Fn<nint>([GoFunc("fnInt[...].func1")] () => 8)); }

internal static Getter<K, nint> oneK<K>() { return new OneᴠGetter<K>(new One()); }
internal static Getter<K, nint> cnt<K>() { return new CntжGetter<K>(Ꮡ(new Cnt(4))); }
internal static Getter<K, @string> someK<K>() { return new SomeᴠGetter<@string, K>(new Some<@string>("k")); }
internal static Getter<K, V> someKV<K, V>(V v) { return new SomeᴠGetter<V, K>(new Some<V>(v.ΔCopy())); }
internal static Getter<K, slice<V>> valsKV<K, V>() { return new ValsжGetter<V, K>(Ꮡ(new Vals<V>())); }
internal static Getter<T, slice<nint>> valsT<T>() { return new ValsжGetter<nint, T>(Ꮡ(new Vals<nint>())); }
internal static Getter<K, bool> fnK<K>() { return new FnᴠGetter<bool, K>(new Fn<bool>([GoFunc("fnK[...].func1")] () => true)); }
internal static Limited<T, nint> limited<T>()
    where T : /* Num */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return new OneᴠLimited<T>(new One()); }
internal static Shown<T, slice<nint>> shown<T>()
    where T : fmt.Stringer
{ return new ValsжShown<nint, T>(Ꮡ(new Vals<nint>())); }

internal static lib.Option<T> libSome<T>() { return new lib_SomeᴠOption<nint, T>(new lib.Some<nint>(V: 5)); }
internal static lib.Getter<T, nint> libGet<T>() { return new lib_Someᴠlib_Getter<nint, T>(new lib.Some<nint>(V: 6)); }
internal static Getter<T, @string> libOwn<T>() { return new lib_SomeᴠGetter<@string, T>(new lib.Some<@string>(V: "own")); }
internal static Getter<T, slice<nint>> libPtr<T>() { return new lib_PtrжGetter<nint, T>(Ꮡ(new lib.Ptr<nint>(V: 7))); }
internal static lib.Getter<K, slice<V>> libPtrV<K, V>() { return new lib_Ptrжlib_Getter<V, K>(Ꮡ(new lib.Ptr<V>())); }
internal static lib.Getter<K, nint> libOne<K>() { return new lib_OneᴠGetter<K>(new lib.One()); }
internal static lib.Getter<K, nint> mine<K>() { return new Oneᴠlib_Getter<K>(new One()); }
internal static lib.Getter<K, @string> mineSome<K>() { return new Someᴠlib_Getter<@string, K>(new Some<@string>("mine")); }

partial struct pair<A, B> {
    internal @string s;
}

internal static @string Named⁔<A, B>(/*this*/ ref pair<A, B> p) { return p.s; }

partial struct vpair<A, B> {
    internal @string s;
}

internal static @string Named⁔<A, B>(/*this*/ vpair<A, B> p) { return p.s; }

public static Named<A> AsA<A, B>(@string s) { return new pairжNamed<A, B, A>(Ꮡ(new pair<A, B>(s))); }
public static Named<B> AsB<A, B>(@string s) { return new pairжNamed<A, B, B>(Ꮡ(new pair<A, B>(s))); }
public static Named<A> VAsA<A, B>(@string s) { return new vpairᴠNamed<A, B, A>(new vpair<A, B>(s)); }
public static Named<B> VAsB<A, B>(@string s) { return new vpairᴠNamed<A, B, B>(new vpair<A, B>(s)); }

internal static partial void adapters() {
    foreach (var (_, o) in range(slice<Option<@string>>([someInt<@string>(), someStr<@string>(), someT<@string>((@string)"x"), valsInt<@string>(), fnInt<@string>()]))) {
        fmt.Printf("%s %T\n"u8, o.Name(), o);
    }
    fmt.Println(someTs<nint>(1).Name(), AreEqual(someInt<nint>(), someInt<nint>()), AreEqual(someInt<nint>(), ((Option<nint>)new SomeᴠOption<nint, nint>(new Some<nint>(3)))));
    var (s, ok) = someInt<bool>()._<Some<nint>>(ᐧ);
    var (_, bad) = someInt<bool>()._<Some<bool>>(ᐧ);
    fmt.Println(s.v, ok, bad);

    var g = cnt<@string>();
    g.Get();
    var evalᴛ1 = oneK<@string>();
    var evalᴛ2 = evalᴛ1.Get();
    var evalᴛ3 = g.Get();
    var evalᴛ4 = someK<nint>();
    var evalᴛ5 = evalᴛ4.Get();
    var evalᴛ6 = someKV<nint, float64>(2.5D);
    var evalᴛ7 = evalᴛ6.Get();
    var evalᴛ8 = valsKV<nint, @string>();
    var evalᴛ9 = evalᴛ8.Get();
    var evalᴛ10 = valsT<@string>();
    var evalᴛ11 = evalᴛ10.Get();
    var evalᴛ12 = fnK<nint>();
    var evalᴛ13 = evalᴛ12.Get();
    fmt.Println(evalᴛ2, evalᴛ3, g._<Getter<@string, nint>, ж<Cnt>>().n, evalᴛ5, evalᴛ7, evalᴛ9, evalᴛ11, evalᴛ13);
    fmt.Println(limited<@string>().Get(), shown<id>().Get());
    fmt.Printf("%T %T %T\n"u8, someKV<nint, @string>((@string)"a"), valsKV<nint, bool>(), someKV<nint, any>(default));

    fmt.Println(libSome<@string>().Name(), libGet<@string>().Get(), libOwn<nint>().Get(), libPtr<@string>().Get(), libPtrV<nint, bool>().Get(), libOne<@string>().Get(), mine<@string>().Get(), mineSome<nint>().Get());
    fmt.Printf("%T %T %T\n"u8, libSome<@string>(), libPtrV<nint, bool>(), libOwn<nint>());

    fmt.Println(AsA<nint, @string>("a").Named(), AsB<nint, @string>("b").Named(), VAsA<nint, @string>("c").Named(), VAsB<nint, @string>("d").Named());
    fmt.Printf("%T %T\n"u8, AsA<nint, @string>("a"), VAsB<nint, @string>("d"));
    Named<nint> n = AsA<nint, @string>("a");
    (_, ok) = n._<ж<pair<nint, @string>>>(ᐧ);
    Named<@string> v = VAsB<nint, @string>("d");
    fmt.Println(ok, AreEqual(v, VAsB<nint, @string>("d")), AreEqual(v, ((Named<@string>)new vpairᴠNamed<bool, @string, @string>(new vpair<bool, @string>("d")))));
}

internal static void main() {
    adapters();
    locals();
    partials();
    nilArguments();
    constrained();
    methodValues();
    asConstraints();
}

} // end main_package

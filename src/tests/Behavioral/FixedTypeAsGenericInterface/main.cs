namespace go;

using fmt = fmt_package;
using lib = FixedTypeAsGenericInterface.lib_package;
using FixedTypeAsGenericInterface;

partial class main_package {

partial interface Option<T> {
    @string Name();
}
partial struct Some<T> {
    internal T v;
}
partial struct None {
}
partial struct Ptr<T> {
    internal T v;
}

public static @string Name<T>(this Some<T> s) {
    s = s.ΔClone();

    return fmt.Sprintf("some %v"u8, (s.v.ΔCopy()).OrTypedNilOf());
}

public static @string Name(this None _) { return "none"; }
public static @string Name<T>(this ref Ptr<T> p) { return fmt.Sprintf("ptr %v"u8, (p.v.ΔCopy()).OrTypedNilOf()); }

partial interface Getter<K, V> {
    V Get();
}
partial struct One {
}
partial struct Pair<A, B> {
    internal A a;
    internal B b;
}

public static nint Get(this One _) { return 1; }
public static B Get<A, B>(this Pair<A, B> p) { return p.b.ΔCopy(); }

internal static Option<T> inst<T>() { return ((any)(new Some<nint>(3)))._<Option<T>>(); }
internal static Option<T> instPtr<T>() { return ((any)((Ꮡ(new Ptr<@string>("s"))).OrTypedNil()))._<Option<T>>(); }
internal static Option<T> instOwn<T>(T v) { return new Some<T>(v.ΔCopy()); }
internal static Option<T> instBoth<T>(T v) { return ((any)(new Some<slice<T>>([v.ΔCopy()])))._<Option<T>>(); }
internal static Option<T> none<T>() { return new NoneᴠOption<T>(new None()); }
internal static Getter<K, nint> one<K>() { return ((any)(new One()))._<Getter<K, nint>>(); }
internal static Getter<K, @string> pair<K>(K k) { return ((any)(new Pair<nint, @string>(1, "p")))._<Getter<K, @string>>(); }
internal static Getter<K, K> pairK<K>(K k) { return ((any)(new Pair<nint, K>(1, k.ΔCopy())))._<Getter<K, K>>(); }
internal static Option<T> foreign<T>() { return ((any)(new lib.Some<bool>()))._<Option<T>>(); }
internal static lib.Option<T> foreignIf<T>() { return ((any)(new Some<nint>(4)))._<lib.Option<T>>(); }
internal static lib.Option<T> foreignBoth<T>() { return ((any)(new lib.Some<nint>(V: 4)))._<lib.Option<T>>(); }

partial struct S {
    internal nint n;
}

public static bool Same(this ж<S> Ꮡs, ж<S> o) { return Ꮡs == o; }

partial interface I<T> 
    /* where T : I[T] (not a C# clause: a pointer does not implement I[T]) */{
    bool Same(T _);
}

public delegate T Fn<T>();
public delegate @string FnI();
partial struct M /*map[@string, nint]*/;
partial interface Setter<T> {
    void Set(T _);
}
partial struct box<T> {
    internal T v;
}

public static @string Name<T>(this Fn<T> f) { return "fn"; }
public static partial @string Name(this FnI f) { return "fni "u8 + f(); }
public static nint Get(this M m) { return m["a"]; }
internal static void Set<T>(this ref box<T> b, T v) { builtin.assign(ref b.v, v); }
internal static T Get<T>(this box<T> b) { return b.v.ΔCopy(); }

internal static Option<T> nilPtr<T>() {
    ж<Ptr<@string>> p = default;
    return ((any)((p).OrTypedNil()))._<Option<T>>();
}

internal static Option<T> ptrVar<T>(ж<Ptr<nint>> p) { return ((any)((p).OrTypedNil()))._<Option<T>>(); }
internal static Option<T> fnFixed<T>() { return ((any)(new Fn<nint>([GoFunc("fnFixed[...].func1")] () => 1)))._<Option<T>>(); }
internal static Option<T> fnPlain<T>() { return new FnIᴠOption<T>(new FnI([GoFunc("fnPlain[...].func1")] () => "x")); }
internal static Getter<K, nint> mapGet<K>() { return ((any)(new M(new map<@string, nint>{["a"] = 6})))._<Getter<K, nint>>(); }
internal static Setter<slice<T>> boxSet<T>(ж<box<slice<T>>> b) { return new boxжSetter<slice<T>>(b); }
internal static Getter<K, slice<T>> boxGet<K, T>(T v) { return ((any)(new box<slice<T>>([v.ΔCopy()])))._<Getter<K, slice<T>>>(); }
internal static Getter<K, @string> boxGetK<K>() { return ((any)(new box<@string>("b")))._<Getter<K, @string>>(); }
internal partial struct assign_s<T> /*dyn*/ {
    internal Option<T> o;
}

internal static Option<T> /*o*/ assign<T>() {
    Option<T> o = default;

    o = ((any)(new Some<nint>(7)))._<Option<T>>();
    slice<Option<T>> list = default;
    list = append(list, (Option<T>)(((any)(new Some<bool>(true)))._<Option<T>>()), (Option<T>)(((any)((Ꮡ(new Ptr<nint>(8))).OrTypedNil()))._<Option<T>>()), (Option<T>)(new NoneᴠOption<T>(new None())), o);
    var m = new map<@string, Option<T>>{["a"] = ((any)(new Some<@string>("m")))._<Option<T>>()};
    var s = new assign_s<T>(((any)(new Some<uint8>(9)))._<Option<T>>());
    foreach (var (_, each) in range(list)) {
        fmt.Print(each.Name(), ", ");
    }
    fmt.Print(m["a"].Name(), ", ", s.o.Name(), ", ", take<T>(((any)(new Some<int8>(1)))._<Option<T>>()), "; ");
    return o;
}
internal static partial @string take<T>(Option<T> o) { return o.Name(); }
internal static @string deferred<T>() {
    [GoFunc("deferred[...].func1")] Option<T> f() => ((any)(new Some<nint>(5)))._<Option<T>>();
    return f().Name();
}

partial struct holder<T> {
    internal Option<T> o;
}

internal static void set<T>(this ref holder<T> h) { h.o = ((any)(new Some<nint>(11)))._<Option<T>>(); }
internal static Option<T> get<T>(this holder<T> h) { return ((any)(new Some<@string>("held")))._<Option<T>>(); }

internal static (Getter<@string, A>, Option<B>) two<A, B>(A a, B b) { return (((any)(new Pair<nint, A>(1, a.ΔCopy())))._<Getter<@string, A>>(), ((any)(new Some<A>(a.ΔCopy())))._<Option<B>>()); }

internal static void main() {
    fmt.Println(inst<@string>().Name(), instPtr<nint>().Name(), instOwn<@string>((@string)"x").Name(), instBoth<nint>(5).Name(), none<bool>().Name());
    fmt.Println(one<@string>().Get(), pair<@string>((@string)"k").Get(), pairK<float64>(2.5D).Get());
    fmt.Println(foreign<nint>().Name(), foreignIf<nint>().Name(), foreignBoth<@string>().Name());
    var (_, isSome) = inst<@string>()._<Some<nint>>(ᐧ);
    var (_, isOther) = inst<@string>()._<Some<@string>>(ᐧ);
    var (p, isPtr) = instPtr<nint>()._<ж<Ptr<@string>>>(ᐧ);
    fmt.Println(isSome, isOther, isPtr, p.v);
    fmt.Printf("%T %T %T\n"u8, inst<@string>(), one<@string>(), instBoth<nint>(1));
    Option<@string> o = inst<@string>();
    var o2 = inst<@string>();
    fmt.Println(AreEqual(o, o2), AreEqual(o, none<@string>()));
    var s = Ꮡ(new S());
    I<ж<S>> i = new SжI(s);
    fmt.Println(i.Same(s), i.Same((ж<S>)nil));
    lib.I<lib.жI<lib.W>> w = new lib.жI<lib.W>(Ꮡ(new lib.W()));
    fmt.Println(w.Same((ж<lib.W>)nil));
    var np = nilPtr<nint>();
    var (_, isNil) = np._<ж<Ptr<@string>>>(ᐧ);
    fmt.Println(np == nil, isNil, fmt.Sprintf("%T"u8, np));
    var pv = Ꮡ(new Ptr<nint>(1));
    var ov = ptrVar<@string>(pv);
    pv.v = 2;
    fmt.Println(ov.Name(), AreEqual(ov, ptrVar<@string>(pv)), ov._<Option<@string>, ж<Ptr<nint>>>() == pv);
    fmt.Println(fnFixed<@string>().Name(), fnPlain<nint>().Name(), mapGet<bool>().Get());
    var bs = Ꮡ(new box<slice<nint>>());
    boxSet<nint>(bs).Set(slice<nint>([1, 2]));
    var evalᴛ1 = boxGet<@string, nint>(3);
    var evalᴛ2 = evalᴛ1.Get();
    var evalᴛ3 = boxGetK<nint>();
    var evalᴛ4 = evalᴛ3.Get();
    fmt.Println(bs.v, evalᴛ2, evalᴛ4);
    fmt.Println(assign<float64>().Name(), deferred<nint>());
    holder<nint> h = default;
    h.set();
    fmt.Println(h.o.Name(), h.get().Name());
    var (g1, o1) = two<@string, nint>((@string)"a", 2);
    fmt.Println(g1.Get(), o1.Name());
    var npʗ1 = np;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("recovered", recover() != nil);
        }, ref ᒐ);
        fmt.Println(npʗ1.Name());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    selfConstrained();
    choices();
}

} // end main_package

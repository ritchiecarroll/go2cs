namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Option<T> {
    void @sealed();
    @string Name();
}

partial struct Some<T> {
    internal T val;
}

internal static void @sealed<T>(this Some<T> s) { }

public static @string Name<T>(this Some<T> s) {
    s = s.ΔClone();

    return fmt.Sprint("some ", (s.val.ΔCopy()).OrTypedNilOf());
}

partial struct None {
    internal @string why;
}

internal static void @sealed(this None _) { }
public static @string Name(this None n) { return "none"u8 + n.why; }

partial struct Count {
    internal nint n;
}

internal static void @sealed(this ref Count c) { }

public static @string Name(this ref Count c) {
    c.n++;
    return fmt.Sprint("count ", c.n);
}

partial struct Code /*num:nint*/;

internal static void @sealed(this Code _) { }
public static @string Name(this Code c) { return fmt.Sprint("code ", (nint)c); }

partial interface Pair<K, V> {
    @string Name();
}

internal static Option<T> find<T>(T v, bool ok) {
    if (ok) {
        return new SomeᴠOption<T, T>(new Some<T>(v.ΔCopy()));
    }
    return new NoneᴠOption<T>(new None());
}

internal static (Option<T>, error) pointer<T>(ж<Count> c) { return (new CountжOption<T>(c), default); }

internal static Option<T> /*o*/ code<T>() {
    Option<T> o = default;

    o = new CodeᴠOption<T>(((Code)7));
    return o;
}

internal static Pair<K, V> pair<K, V>() { return new NoneᴠPair<K, V>(new None(" pair")); }
internal static Pair<K, V> swap<V, K>() { return new NoneᴠPair<K, V>(new None(" swap")); }
internal static slice<Option<T>> list<T>() { return [new NoneᴠOption<T>(new None("1")), new CountжOption<T>(Ꮡ(new Count())), new CodeᴠOption<T>(((Code)1))]; }
internal static partial @string show<T>(Option<T> o) { return o.Name(); }
internal static @string argument<T>() { return show<T>(new NoneᴠOption<T>(new None(" argument"))); }

partial struct Inner {
    internal nint n;
}

internal static void @sealed(this ref Inner i) { }

public static @string Name(this ref Inner i) {
    i.n++;
    return fmt.Sprint("inner ", i.n);
}

partial struct Outer {
    /*embed*/ public Inner Inner;
}
partial struct Deep {
    /*embed*/ public ж<Outer> Outer;
}
partial struct Arr /*[2]nint*/;

internal static void @sealed(this Arr _) { }

public static @string Name(this Arr a) {
    a = a.Clone();

    return fmt.Sprint("arr ", a[0], a[1]);
}

internal static Option<T> outer<T>(ж<Outer> o) { return new OuterжOption<T>(o); }
internal static Option<T> deep<T>(ж<Outer> o) { return new DeepᴠOption<T>(new Deep(o)); }
internal static Option<T> arr<T>() { return new ArrᴠOption<T>(new Arr(new nint[]{1, 2}.array())); }

partial struct box<T> {
    internal Option<T> o;
}

internal static void reset<T>(this ref box<T> b) { b.o = new NoneᴠOption<T>(new None(" reset")); }

internal static Func<@string> methodValue<T>() {
    Option<T> o = new NoneᴠOption<T>(new None(" value"));
    return o.Name;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case None vΔ1: {
        return "None"u8 + vΔ1.why;
    }
    case ж<Count> vΔ1: {
        return "*Count";
    }
    case Code vΔ1: {
        return "Code";
    }
    case Some<nint> vΔ1: {
        return "Some[int]";
    }}
    return "other";
}

internal static partial void main() {
    var (a, b) = (find<nint>(1, true), find<nint>(1, false));
    fmt.Println(a.Name(), b.Name(), kind(a), kind(b));
    fmt.Printf("%T %T %v %+v\n"u8, a, b, a, b);
    var (n, ok) = b._<None>(ᐧ);
    fmt.Println(n, ok, AreEqual(b, ((Option<nint>)new None())), AreEqual(b, find<nint>(2, false)), AreEqual(b, a), AreEqual(((any)b), ((any)new None())));

    var c = Ꮡ(new Count());
    var (p, err) = pointer<@string>(c);
    p.Name();
    var evalᴛ1 = p.Name();
    var evalᴛ2 = p._<Option<@string>, ж<Count>>() == c;
    var evalᴛ3 = kind(p);
    fmt.Println(evalᴛ1, c.n, err, evalᴛ2, evalᴛ3, AreEqual(p, ((Option<@string>)new CountжOption(c))));
    fmt.Println(code<bool>().Name(), kind(code<bool>()), AreEqual(code<bool>(), ((Option<bool>)((Code)7))));
    fmt.Println(pair<@string, nint>().Name(), swap<nint, @string>().Name());

    foreach (var (_, o) in range(list<float64>())) {
        fmt.Print(o.Name(), " ", kind(o), "; ");
    }
    fmt.Println(argument<nint>(), methodValue<nint>()());

    var @in = Ꮡ(new Outer());
    var evalᴛ4 = outer<nint>(@in);
    var evalᴛ5 = evalᴛ4.Name();
    var evalᴛ6 = deep<nint>(@in);
    var evalᴛ7 = evalᴛ6.Name();
    var evalᴛ8 = arr<nint>();
    var evalᴛ9 = evalᴛ8.Name();
    var evalᴛ10 = arr<nint>();
    fmt.Println(evalᴛ5, evalᴛ7, @in.n, evalᴛ9, AreEqual(evalᴛ10, ((Option<nint>)new Arr(new nint[]{1, 2}.array()))));

    var x = new box<nint>();
    x.reset();
    fmt.Println(x.o.Name(), x);

    var m = new map<Option<nint>, @string>{[find<nint>(0, false)] = "none", [find<nint>(5, true)] = "five"};
    fmt.Println(m[new None()], m[new SomeᴠOption<nint, nint>(new Some<nint>(5))], len(m));
}

} // end main_package

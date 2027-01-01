namespace go;

using fmt = fmt_package;
using iter = iter_package;
using reflect = reflect_package;
using slices = slices_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct S {
    internal array<nint> id = new(3);
    internal nint n;
}

partial struct plain {
    internal @string name;
    internal nint n;
}

partial struct named /*[2]nint*/;

partial struct Box<T> {
    internal T v;
}

partial struct Pair<K, V> {
    internal K k;
    internal V v;
}

partial struct nest<T> {
    internal Box<T> @in;
    internal array<T> arr = new(2);
    internal nint n;
}

partial struct outer {
    internal Box<S> b;
    internal nint n;
}

partial struct embed<T> {
    /*embed*/ public Box<T> Box;
    internal nint n;
}

partial struct mixed<T> {
    public T Pub;
    internal T pri;
}

partial struct wrap /*Box<S>*/;

internal static slice<T> zeros<T>(nint n) { return new slice<T>(n); }
internal static slice<T> zerosCap<T>(nint n, nint c) { return new slice<T>(n, c); }
internal static slice<Box<T>> boxes<T>(nint n) { return new slice<Box<T>>(n); }

internal static /*[2]*/ array<T> arr<T>() {
    array<T> a = new(2);
    return a.Clone();
}

internal static /*[2]*/ ж<array<T>> newArr<T>() { return Ꮡ(new array<T>(2)); }
internal static /*[3]*/ array<T> lit<T>(T x) { return array<T>(3, [x.ΔCopy()]); }
internal static /*[3]*/ array<T> sparse<T>(T x) { return new array<T>(3){[1] = x.ΔCopy()}; }
internal static slice<T> sparseSlice<T>(T x) { return new slice<T>(3){[2] = x.ΔCopy()}; }

internal static Box<T> missBox<T>() {
    var m = new map<@string, Box<T>>{};
    return m["x", builtin.GoZero<Box<T>, T>].ΔClone();
}

internal static Box<T> varBox<T>() {
    Box<T> b = builtin.GoZero<Box<T>, T>();
    return b;
}

internal static ж<Box<T>> newBox<T>() { return @new<Box<T>, T>(); }
internal static Box<T> emptyLit<T>() { return new Box<T>(); }
internal static Pair<K, V> half<K, V>(K k) { return new Pair<K, V>(k: k.ΔCopy(), v: golib.GoTypeArgZero.Of<V>()); }
internal static slice<T> grow<T>(slice<T> s, nint n) { return appendꓸꓸꓸ(s, makeꓸꓸꓸ<T>(n)); }

internal static T chans<T>() {
    var c = new channel<Box<T>>(1);
    close(c);
    var b = ᐸꟷ(c);
    return b.v.ΔCopy();
}

internal static slice<slice<T>> nested<T>() {
    var s = new slice<slice<T>>(2);
    s[0] = new slice<T>(1);
    return s;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static any write(slice<S> s) {
    s[0].id[1] = 7;
    return s;
}

partial struct row {
    internal array<nint> v = new(3);
}

partial struct Cache<K, V> {
    internal map<K, V> m;
    internal channel<V> ch;
}

public static ж<Cache<K, V>> NewCache<K, V>() {
    return Ꮡ(new Cache<K, V>(m: new map<K, V>{}, ch: new channel<V>(0)));
}

public static (V, bool) Get<K, V>(this ref Cache<K, V> c, K k) {
    var (v, ok) = c.m[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    return (v, ok);
}

public static V Value<K, V>(this ref Cache<K, V> c, K k) {
    var v = c.m[k, builtin.GoZero<V>].ΔCopy();
    return v;
}

public static (V v, bool ok) Named<K, V>(this ref Cache<K, V> c, K k) {
    V v = default!;
    bool ok = default;

    (v, ok) = c.m[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    return (v, ok);
}

public static V Zero<K, V>(this ref Cache<K, V> c) {
    V zero = builtin.GoZero<V>();
    return zero;
}

public static (V, bool) Closed<K, V>(this ref Cache<K, V> c) {
    close(c.ch);
    var (v, ok) = ᐸꟷ(c.ch, ꟷ);
    return (v, ok);
}

public static (V, bool) Assert<K, V>(this ref Cache<K, V> c, any x) {
    var (v, ok) = x._<V>(ᐧ, []);
    return (v.ΔCopy(), ok);
}

public static ж<V> New<K, V>(this ref Cache<K, V> c) { return @new<V>(); }
public static slice<V> Rows<K, V>(this ref Cache<K, V> c, nint n) { return new slice<V>(n); }

public static V Take<K, V>(this ref Cache<K, V> c, /*<-*/channel<V> ch) {
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var v): {
        return v;
    }}
    return default;
}

internal static void arrayCacheArms() {
    var c = NewCache<@string, row>();
    [GoFunc("arrayCacheArms.func1")] any set(row r, bool ok) {
        r = r.ΔClone();
        r.v[2] = 9;
        return fmt.Sprint(r, len(r.v), ok);
    }

    var cʗ1 = c;
    var setʗ1 = set;
    @try("cache miss, empty", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func2")] () => {
        var (ᴛ1, ᴛ2) = cʗ1.Get((@string)"a");
        return setʗ1(ᴛ1, ᴛ2);
    });
    var cʗ2 = c;
    var setʗ2 = set;
    @try("cache value, empty", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func3")] () => setʗ2(cʗ2.Value((@string)"a"), false));
    var cʗ3 = c;
    var setʗ3 = set;
    @try("cache named, empty", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func4")] () => {
        var (ᴛ3, ᴛ4) = cʗ3.Named((@string)"a");
        return setʗ3(ᴛ3, ᴛ4);
    });
    var cʗ4 = c;
    var setʗ4 = set;
    @try("cache zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func5")] () => setʗ4(cʗ4.Zero(), false));
    var cʗ5 = c;
    var setʗ5 = set;
    @try("cache closed channel", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func6")] () => {
        var (ᴛ5, ᴛ6) = cʗ5.Closed();
        return setʗ5(ᴛ5, ᴛ6);
    });
    var cʗ6 = c;
    var setʗ6 = set;
    @try("cache failed assertion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func7")] () => {
        var (ᴛ7, ᴛ8) = cʗ6.Assert((nint)7);
        return setʗ6(ᴛ7, ᴛ8);
    });
    var cʗ7 = c;
    var setʗ7 = set;
    @try("cache assertion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func8")] () => {
        var (ᴛ9, ᴛ10) = cʗ7.Assert(new row(array<nint>(3, [1])));
        return setʗ7(ᴛ9, ᴛ10);
    });
    var cʗ8 = c;
    var setʗ8 = set;
    @try("cache new", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func9")] () => setʗ8(cʗ8.New().Value, false));
    var cʗ9 = c;
    var setʗ9 = set;
    @try("cache rows", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func10")] () => setʗ9(cʗ9.Rows(2)[1], false));
    var cʗ10 = c;
    var setʗ10 = set;
    @try("cache select", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func11")] () => setʗ10(cʗ10.Take(cʗ10.ch.AsRecvOnly()), false));

    c.m["a"] = new row(array<nint>([1, 2, 3]));
    var cʗ11 = c;
    var setʗ11 = set;
    @try("cache hit", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func12")] () => {
        var (ᴛ11, ᴛ12) = cʗ11.Get((@string)"a");
        return setʗ11(ᴛ11, ᴛ12);
    });
    var cʗ12 = c;
    @try("cache hit again", [GoFunc("arrayCacheArms.func13")] () => {
        var (v, ok) = cʗ12.Get((@string)"a");
        return fmt.Sprint(v, ok);
    });
    var cʗ13 = c;
    var setʗ12 = set;
    @try("cache miss", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func14")] () => {
        var (ᴛ13, ᴛ14) = cʗ13.Get((@string)"b");
        return setʗ12(ᴛ13, ᴛ14);
    });
    var cʗ14 = c;
    @try("cache miss ==", [GoFunc("arrayCacheArms.func15")] () => cʗ14.Value((@string)"b") == new row());
    @try("cache pull", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("arrayCacheArms.func16")] () => { GoFrame ᒐ = default; try {
        var (next, stop) = iter.Pull(slices.Values<slice<row>, row>(slice<row>([new(array<nint>(3, [4]))])));
        var stopʗ1 = stop;
        defer(stopʗ1, ref ᒐ);
        var (a, ok) = next();
        var (b, end) = next();
        return fmt.Sprint(a, ok, b, end);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
}

partial struct rowArray /*[3]nint*/;

internal static void namedArrayCacheArms() {
    var c = NewCache<@string, rowArray>();
    [GoFunc("namedArrayCacheArms.func1")] any set(rowArray r, bool ok) {
        r = r.Clone();
        r[2] = 9;
        return fmt.Sprint(r, len(r), ok);
    }

    var cʗ1 = c;
    var setʗ1 = set;
    @try("named array miss", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func2")] () => {
        var (ᴛ15, ᴛ16) = cʗ1.Get((@string)"a");
        return setʗ1(ᴛ15, ᴛ16);
    });
    var cʗ2 = c;
    var setʗ2 = set;
    @try("named array value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func3")] () => setʗ2(cʗ2.Value((@string)"a"), false));
    var cʗ3 = c;
    var setʗ3 = set;
    @try("named array result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func4")] () => {
        var (ᴛ17, ᴛ18) = cʗ3.Named((@string)"a");
        return setʗ3(ᴛ17, ᴛ18);
    });
    var cʗ4 = c;
    var setʗ4 = set;
    @try("named array zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func5")] () => setʗ4(cʗ4.Zero(), false));
    var cʗ5 = c;
    var setʗ5 = set;
    @try("named array closed channel", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func6")] () => {
        var (ᴛ19, ᴛ20) = cʗ5.Closed();
        return setʗ5(ᴛ19, ᴛ20);
    });
    var cʗ6 = c;
    var setʗ6 = set;
    @try("named array failed assertion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func7")] () => {
        var (ᴛ21, ᴛ22) = cʗ6.Assert((nint)7);
        return setʗ6(ᴛ21, ᴛ22);
    });
    var cʗ7 = c;
    var setʗ7 = set;
    @try("named array new", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func8")] () => setʗ7(cʗ7.New().Value, false));
    var cʗ8 = c;
    var setʗ8 = set;
    @try("named array rows", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedArrayCacheArms.func9")] () => setʗ8(cʗ8.Rows(2)[1], false));
}

internal static void typeArgArms() {
    @try("make", [GoFunc("typeArgArms.func1")] () => zeros<S>(2));
    @try("make ==", [GoFunc("typeArgArms.func2")] () => zeros<S>(2)[0] == new S());
    @try("make write", [GoFunc("typeArgArms.func3")] () => write(zeros<S>(2)));
    @try("make cap", [GoFunc("typeArgArms.func4")] () => zerosCap<S>(0, 3)[..3]);
    @try("make named", [GoFunc("typeArgArms.func5")] () => zeros<named>(2));
    @try("make plain", [GoFunc("typeArgArms.func6")] () => zeros<plain>(2));
    @try("make int", [GoFunc("typeArgArms.func7")] () => zeros<nint>(2));
    @try("make string", [GoFunc("typeArgArms.func8")] () => len(zeros<@string>(2)));
    @try("make outer", [GoFunc("typeArgArms.func9")] () => zeros<outer>(1));
    @try("make wrap", [GoFunc("typeArgArms.func10")] () => zeros<wrap>(1));
    @try("make boxes", [GoFunc("typeArgArms.func11")] () => boxes<S>(2));
    @try("array", [GoFunc("typeArgArms.func12")] () => arr<S>());
    @try("new array", [GoFunc("typeArgArms.func13")] () => newArr<S>().Value.Clone());
    @try("array lit", [GoFunc("typeArgArms.func14")] () => lit(new S(n: 1)));
    @try("array sparse", [GoFunc("typeArgArms.func15")] () => sparse(new S(n: 1)));
    @try("slice sparse", [GoFunc("typeArgArms.func16")] () => sparseSlice(new S(n: 1)));
    @try("map miss box", [GoFunc("typeArgArms.func17")] () => missBox<S>());
    @try("var box", [GoFunc("typeArgArms.func18")] () => varBox<S>());
    @try("new box", [GoFunc("typeArgArms.func19")] () => newBox<S>().Value.ΔClone());
    @try("empty lit", [GoFunc("typeArgArms.func20")] () => emptyLit<S>());
    @try("half lit", [GoFunc("typeArgArms.func21")] () => half<nint, S>(1));
    @try("grow", [GoFunc("typeArgArms.func22")] () => grow(slice<S>([new(n: 1)]), 2));
    @try("closed chan box", [GoFunc("typeArgArms.func23")] () => chans<S>());
    @try("nested make", [GoFunc("typeArgArms.func24")] () => nested<S>());
    @try("concrete var", [GoFunc("typeArgArms.func25")] () => {
        Box<S> b = new();
        return b.ΔClone();
    });
    @try("concrete var write", [GoFunc("typeArgArms.func26")] () => {
        Box<S> b = new();
        b.v.id[1] = 5;
        return b.ΔClone();
    });
    @try("concrete ==", [GoFunc("typeArgArms.func27")] () => {
        Box<S> b = new();
        return b == new Box<S>();
    });
    @try("concrete miss", [GoFunc("typeArgArms.func28")] () => {
        var m = new map<nint, Box<S>>{};
        return m[1].ΔClone();
    });
    @try("concrete make", [GoFunc("typeArgArms.func29")] () => new slice<Box<S>>(2, () => new()));
    @try("concrete new", [GoFunc("typeArgArms.func30")] () => @new<Box<S>>().Value);
    @try("concrete pair", [GoFunc("typeArgArms.func31")] () => new Pair<S, nint>());
    @try("concrete half", [GoFunc("typeArgArms.func32")] () => new Pair<nint, S>(k: 1, v: new()));
    @try("concrete array", [GoFunc("typeArgArms.func33")] () => {
        array<Box<S>> a = new(2, () => new());
        return a.Clone();
    });
    @try("nest", [GoFunc("typeArgArms.func34")] () => {
        nest<S> x = new();
        return x.ΔClone();
    });
    @try("nest lit", [GoFunc("typeArgArms.func35")] () => new nest<S>(n: 1, @in: new()));
    @try("nest plain", [GoFunc("typeArgArms.func36")] () => new nest<plain>(n: 1));
    @try("outer", [GoFunc("typeArgArms.func37")] () => {
        outer o = new();
        return o.ΔClone();
    });
    @try("outer lit", [GoFunc("typeArgArms.func38")] () => new outer(n: 1, b: new()));
    @try("embed", [GoFunc("typeArgArms.func39")] () => {
        embed<S> e = new(nil);
        return e.ΔClone();
    });
    @try("embed lit", [GoFunc("typeArgArms.func40")] () => new embed<S>(n: 1));
    @try("mixed", [GoFunc("typeArgArms.func41")] () => new mixed<S>(Pub: new S(n: 1), pri: new()));
    @try("wrap", [GoFunc("typeArgArms.func42")] () => {
        wrap w = new();
        return w.ΔClone();
    });
    @try("box box", [GoFunc("typeArgArms.func43")] () => {
        Box<Box<S>> b = new();
        return b.ΔClone();
    });
    @try("reflect zero", [GoFunc("typeArgArms.func44")] () => reflect.Zero(reflect.TypeFor<Box<S>>()).Interface());
    @try("reflect new", [GoFunc("typeArgArms.func45")] () => reflect.New(reflect.TypeFor<Box<S>>()).Elem().Interface());
    @try("reflect make", [GoFunc("typeArgArms.func46")] () => reflect.MakeSlice(reflect.TypeFor<slice<Box<S>>>(), 2, 2).Interface());
    @try("slices.Grow", [GoFunc("typeArgArms.func47")] () => slices.Grow<slice<S>, S>(slice<S>(default), 2)[..2]);
    @try("slices.Insert", [GoFunc("typeArgArms.func48")] () => slices.Insert(slice<S>([new(n: 1)]), 0, new S(n: 2)));
    @try("distinct", [GoFunc("typeArgArms.func49")] () => {
        var s = zeros<S>(2);
        s[0].id[0] = 1;
        return s[1].id[0];
    });
    arrayCacheArms();
    namedArrayCacheArms();
}

} // end main_package

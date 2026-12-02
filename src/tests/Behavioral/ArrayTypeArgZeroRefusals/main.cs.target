namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using strings = strings_package;

partial class main_package {

partial struct Cell<T> {
    public T V;
}

partial struct Table<K, T> {
    internal map<K, T> m;
    internal map<K, Cell<T>> cells;
}

public static ж<Table<K, T>> NewTable<K, T>() {
    return Ꮡ(new Table<K, T>(m: new map<K, T>{}, cells: new map<K, Cell<T>>{}));
}

public static void Put<K, T>(this ref Table<K, T> t, K k, T v) {
    t.m[k] = v;
    t.cells[k] = new Cell<T>(v);
}

public static T Zero<K, T>(this ref Table<K, T> t) {
    T z = builtin.GoZero<T>();
    return z;
}

public static (T, bool) Get<K, T>(this ref Table<K, T> t, K k) {
    var (v, ok) = t.m[k, builtin.GoZero<T>, ꟷ];
    return (v, ok);
}

public static (T, bool) GetCell<K, T>(this ref Table<K, T> t, K k) {
    var (c, ok) = t.cells[k, builtin.GoZero<Cell<T>, T>, ꟷ];
    return (c.V, ok);
}

public static T /*v*/ Named<K, T>(this ref Table<K, T> t) {
    T v = builtin.GoZero<T>();

    return v;
}

public static (T, nint n) Blank<K, T>(this ref Table<K, T> t) {
    nint n = default;

    n = 1;
    return (builtin.GoZero<T>(), n);
}

public static ж<T> New<K, T>(this ref Table<K, T> t) {
    return @new<T>();
}

public static ж<T> Store<K, T>(this ref Table<K, T> t, T v) {
    var p = Ꮡ(v);
    return p;
}

public static T AddrZero<K, T>(this ref Table<K, T> t) {
    ref var z = ref heap(builtin.GoZero<T>(), out var Ꮡz);
    var p = Ꮡz;
    return p.ValueSlot;
}

public static T /*v*/ DeferNamed<K, T>(this ref Table<K, T> t) {
    heap(builtin.GoZero<T>(), out var Ꮡv);
    GoFrame ᒐ = default;
    try {
        ref var v = ref Ꮡv.ValueSlot;

        defer([GoFunc("(*Table[...]).DeferNamed.func1")] () => {
            _ = Ꮡv;
        }, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return Ꮡv.ValueSlot;
}

public static bool Has<K, T>(this ref Table<K, T> t, K k) {
    var (_, ok) = t.m[k, ꟷ];
    return ok;
}

public static @string Lookup<K, T>(this ref Table<K, T> t, K k) {
    var (v, ok) = t.m[k, ꟷ]; if (ok) {
        return fmt.Sprint((v).OrTypedNilOf());
    }

    return "missing";
}

partial struct Stack<T> {
    internal slice<T> items;
}

public static void Push<T>(this ref Stack<T> s, T v) {
    s.items = append(s.items, v);
}

public static (T, bool) Pop<T>(this ref Stack<T> s) {
    T zero = builtin.GoZero<T>();
    if (len(s.items) == 0) {
        return (zero, false);
    }

    var v = s.items[len(s.items) - 1];
    s.items = s.items.slice(0, len(s.items) - 1);
    return (v, true);
}

partial struct Cache<K, V> {
    internal map<K, V> m;
}

public static (V v, bool ok) Get<K, V>(this ref Cache<K, V> c, K k) {
    V v = builtin.GoZero<V>();
    bool ok = default;

    (v, ok) = c.m[k, builtin.GoZero<V>, ꟷ];
    return (v, ok);
}

internal static slice<T> fill<T>(nint n) {
    return new slice<T>(n);
}

internal static array<T> pairOf<T>() {
    array<T> a = new(2);
    return a.Clone();
}

internal static Cell<T> zeroCell<T>() {
    Cell<T> c = builtin.GoZero<Cell<T>, T>();
    return c;
}

internal static T addrZero<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    ref var z = ref heap(GoArrayZero.Of<T, Tᴀ>(), out var Ꮡz);
    var p = Ꮡz;
    return p.ValueSlot;
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void @try(@string name, Func<@string> f) {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("try.func1")] () => {
            var r = recover(); if (r != nil) {
                @string text = fmt.Sprint(r);

                nint i = strings.Index(text, " has no length"); if (i >= 0) {
                    text = text.slice(0, i);
                }

                fmt.Printf("%s: panic: %s\n"u8, name, text);
            }
        }, ref ᒐ);

        var evalᴛ1 = f();
        fmt.Printf("%s: %s\n"u8, name, evalᴛ1);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void main() {
    var t = NewTable<@string, array<nint>>();
    t.Put((@string)"a", array<nint>([1, 2]));
    var s = NewTable<@string, slice<@string>>();

    var tʗ1 = t;
    @try("hit", [GoFunc("main.func1")] () => {
        var (v, ok) = tʗ1.Get((@string)"a");
        return fmt.Sprint(v, ok);
    });
    var tʗ2 = t;
    @try("blank miss", [GoFunc("main.func2")] () => fmt.Sprint(tʗ2.Has((@string)"zz")));
    var tʗ3 = t;
    @try("ok-guarded miss", [GoFunc("main.func3")] () => tʗ3.Lookup((@string)"zz"));
    var sʗ1 = s;
    @try("slice zero", [GoFunc("main.func4")] () => fmt.Sprint(sʗ1.Zero() == nil, len(sʗ1.Zero())));
    var sʗ2 = s;
    @try("slice miss", [GoFunc("main.func5")] () => {
        var (v, ok) = sʗ2.Get((@string)"zz");
        return fmt.Sprint(v == nil, ok);
    });
    @try("int cell zero", [GoFunc("main.func6")] () => fmt.Sprint(zeroCell<nint>()));
    @try("companion address-taken zero", [GoFunc("main.func7")] () => fmt.Sprint(addrZero<array<nint>, ᴀ2>()));
    var tʗ4 = t;
    @try("new then store", [GoFunc("main.func8")] () => fmt.Sprint(tʗ4.Store(array<nint>([3, 4])).Value));

    var st = Ꮡ(new Stack<array<nint>>());
    st.Push(array<nint>([3, 4]));
    var c = Ꮡ(new Cache<@string, array<nint>>(m: new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}));

    var stʗ1 = st;
    @try("stack pop", [GoFunc("main.func9")] () => {
        var (v, ok) = stʗ1.Pop();
        return fmt.Sprint(v, ok);
    });
    var cʗ1 = c;
    @try("cache hit", [GoFunc("main.func10")] () => {
        var (v, ok) = cʗ1.Get((@string)"a");
        return fmt.Sprint(v, ok);
    });

    var seq = [GoFunc("main.func11")] (Func<array<nint>, bool> yield) => {
        yield(array<nint>([1, 2]));
    };
    var seq2 = [GoFunc("main.func12")] (Func<@string, array<nint>, bool> yield) => {
        yield("a", array<nint>([1, 2]));
    };
    var seqʗ1 = seq;
    @try("iter.Pull", [GoFunc("main.func13")] () => {
        GoFrame ᒐ = default;
        try {
            var (next, stop) = iter.Pull(builtin.NilSafeDelegateConversion<iter.Seq<array<nint>>, Action<Func<array<nint>, bool>>>(seqʗ1));
            var stopʗ1 = stop;
            defer(stopʗ1, ref ᒐ);
            var (v, ok) = next();
            return fmt.Sprint(v, ok);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
        finally { ᒐ.Run(); }
    });
    var seq2ʗ1 = seq2;
    @try("iter.Pull2", [GoFunc("main.func14")] () => {
        GoFrame ᒐ = default;
        try {
            var (next, stop) = iter.Pull2(builtin.NilSafeDelegateConversion<iter.Seq2<@string, array<nint>>, Action<Func<@string, array<nint>, bool>>>(seq2ʗ1));
            var stopʗ2 = stop;
            defer(stopʗ2, ref ᒐ);
            var (_, v, ok) = next();
            return fmt.Sprint(v, ok);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
        finally { ᒐ.Run(); }
    });

    var m1 = new map<@string, array<nint>>{["a"] = array<nint>([1, 2])};
    var m1ʗ1 = m1;
    @try("maps.Equal miss", [GoFunc("main.func15")] () => fmt.Sprint(maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1ʗ1, new map<@string, array<nint>>{["b"] = array<nint>([1, 2])})));
    var m1ʗ2 = m1;
    @try("maps.Equal hit", [GoFunc("main.func16")] () => fmt.Sprint(maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1ʗ2, new map<@string, array<nint>>{["a"] = array<nint>([1, 2])})));
    var tʗ5 = t;
    @try("var zero", [GoFunc("main.func17")] () => fmt.Sprint(tʗ5.Zero()));
    var tʗ6 = t;
    @try("map miss", [GoFunc("main.func18")] () => {
        var (v, ok) = tʗ6.Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    var tʗ7 = t;
    @try("cell map miss", [GoFunc("main.func19")] () => {
        var (v, ok) = tʗ7.GetCell((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    var tʗ8 = t;
    @try("named result", [GoFunc("main.func20")] () => fmt.Sprint(tʗ8.Named()));
    var tʗ9 = t;
    @try("blank named result", [GoFunc("main.func21")] () => {
        var (ᴛ1, ᴛ2) = tʗ9.Blank();
        return fmt.Sprint(ᴛ1, ᴛ2);
    });
    var tʗ10 = t;
    @try("new", [GoFunc("main.func22")] () => fmt.Sprint(tʗ10.New().Value));
    var tʗ11 = t;
    @try("address-taken zero", [GoFunc("main.func23")] () => fmt.Sprint(tʗ11.AddrZero()));
    var tʗ12 = t;
    @try("deferred named result", [GoFunc("main.func24")] () => fmt.Sprint(tʗ12.DeferNamed()));
    @try("struct zero", [GoFunc("main.func25")] () => fmt.Sprint(zeroCell<array<nint>>()));
    var stʗ2 = st;
    @try("empty stack pop", [GoFunc("main.func26")] () => {
        var (v, ok) = stʗ2.Pop();
        return fmt.Sprint(v, ok);
    });
    var cʗ2 = c;
    @try("cache miss", [GoFunc("main.func27")] () => {
        var (v, ok) = cʗ2.Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });

    @try("make([]T, n) element length (Go: 2)", [GoFunc("main.func28")] () => fmt.Sprint(len(fill<array<nint>>(2)[0])));
    @try("[2]T element length (Go: 2)", [GoFunc("main.func29")] () => fmt.Sprint(len(pairOf<array<nint>>()[0])));

    fmt.Println("not reached in the conversion:", t.Zero());
}

} // end main_package

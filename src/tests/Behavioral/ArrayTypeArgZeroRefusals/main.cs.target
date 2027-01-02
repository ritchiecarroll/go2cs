namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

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
    k = k.ΔCopy();
    v = v.ΔCopy();

    t.m[k] = v.ΔCopy();
    t.cells[k] = new Cell<T>(v.ΔCopy());
}

public static T Zero<K, T>(this ref Table<K, T> t) {
    T z = builtin.GoZero<T>();
    return z;
}

public static (T, bool) Get<K, T>(this ref Table<K, T> t, K k) {
    var (v, ok) = t.m[k, builtin.GoZero<T>, ꟷ].ΔCopy();
    return (v, ok);
}

public static (T, bool) GetCell<K, T>(this ref Table<K, T> t, K k) {
    var (c, ok) = t.cells[k, builtin.GoZero<Cell<T>, T>, ꟷ];
    return (c.V.ΔCopy(), ok);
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
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    return p;
}

public static T AddrZero<K, T>(this ref Table<K, T> t) {
    ref var z = ref heap(builtin.GoZero<T>(), out var Ꮡz);
    var p = Ꮡz;
    return p.ValueSlot.ΔCopy();
}

public static T /*v*/ DeferNamed<K, T>(this ref Table<K, T> t) { heap(builtin.GoZero<T>(), out var Ꮡv); GoFrame ᒐ = default; try {
    ref var v = ref Ꮡv.ValueSlot;

    defer([GoFunc("(*Table[...]).DeferNamed.func1")] () => {
        _ = Ꮡv;
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡv.ValueSlot.ΔCopy(); }

public static bool Has<K, T>(this ref Table<K, T> t, K k) {
    var (_, ok) = t.m[k, ꟷ];
    return ok;
}

public static @string Lookup<K, T>(this ref Table<K, T> t, K k) {
    var (v, ok) = t.m[k, ꟷ].ΔCopy(); if (ok) {
        return fmt.Sprint((v).OrTypedNilOf());
    }

    return "missing";
}

partial struct Stack<T> {
    internal slice<T> items;
}

public static void Push<T>(this ref Stack<T> s, T v) {
    s.items = append(s.items, v.ΔCopy());
}

public static (T, bool) Pop<T>(this ref Stack<T> s) {
    T zero = builtin.GoZero<T>();
    if (len(s.items) == 0) {
        return (zero, false);
    }

    var v = s.items[len(s.items) - 1].ΔCopy();
    s.items = s.items.slice(0, len(s.items) - 1);
    return (v, true);
}

partial struct Cache<K, V> {
    internal map<K, V> m;
}

public static (V v, bool ok) Get<K, V>(this ref Cache<K, V> c, K k) {
    V v = default!;
    bool ok = default;

    (v, ok) = c.m[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    return (v, ok);
}

internal static slice<T> fill<T, Tᴀ>(nint n)
    where Tᴀ : IGoArrayDims
{
    return new slice<T>(n, () => GoArrayZero.Of<T, Tᴀ>());
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

public static slice<T> Fill<K, T>(this ref Table<K, T> t, nint n) {
    return new slice<T>(n);
}

partial struct pairOfT<T> /*[2]T*/;

internal partial struct unreached_s<T> /*dyn*/ {
    internal array<T> a = new(2);
}

internal static (/*[2]*/ array<T> inStruct, /*[2]*/ array<T> received, pairOfT<T> named, slice<Cell<T>> cells) unreached<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    unreached_s<T> s = new();
    var ch = new channel<array<T>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    close(ch);
    pairOfT<T> p = default;
    return (s.a.Clone(), ᐸꟷ(ch), p.Clone(), new slice<Cell<T>>(1));
}

public static /*[2]*/ array<T> PairOf<K, T>(this ref Table<K, T> t) {
    array<T> a = new(2);
    return a.Clone();
}

internal static (T, bool) drained<T>(params variadic<T> valuesʗp) {
    var values = valuesʗp.sslice();

    var ch = new channel<T>(len(values));
    foreach (var (_, vᴛ1) in range(values)) {
        var vΔ1 = vᴛ1.ΔCopy();

        ch.ᐸꟷ(vΔ1.ΔCopy());
    }
    close(ch);
    nint n = 0;
    foreach (var _ᴛ1 in ch) {
        n++;
    }
    if (n != len(values)) {
        throw panic("lost a value");
    }
    var (v, ok) = ᐸꟷ(ch, ꟷ);
    return (v, ok);
}

internal static /*[2]*/ array<T> pairOf<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    array<T> a = new(2, () => GoArrayZero.Of<T, Tᴀ>());
    return a.Clone();
}

internal static T receive<T>(channel<T> ch) { return ᐸꟷ(ch); }

internal static T selected<T>(/*<-*/channel<T> ch) {
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var v): {
        return v;
    }}
    return default;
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
    return p.ValueSlot.ΔCopy();
}

internal static partial void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            @string text = fmt.Sprint(r);

            nint i = strings.Index(text, " has no length"); if (i >= 0) {
                text = text.slice(0, i);
            }

            fmt.Printf("%s: panic: %s\n"u8, name, text);
        }
    }, ref ᒐ);

    fmt.Printf("%s: %s\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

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
    @try("new then store", [GoFunc("main.func8")] () => fmt.Sprint(tʗ4.Store(array<nint>([3, 4])).Value.Clone()));

    var st = Ꮡ(new Stack<array<nint>>());
    st.Push(array<nint>([3, 4]));
    var c = Ꮡ(new Cache<@string, array<nint>>(m: GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2)));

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

    var seq = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] ([GoSigDims("func([2])")] Func<array<nint>, bool> yield) => {
        yield(array<nint>([1, 2]));
    };
    var seq2 = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] ([GoSigDims("func(,[2])")] Func<@string, array<nint>, bool> yield) => {
        yield("a", array<nint>([1, 2]));
    };
    var seqʗ1 = seq;
    @try("iter.Pull", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
        var (next, stop) = iter.Pull((seqʗ1 is {} fnᴛ1 ? new iter.Seq<array<nint>>(fnᴛ1) : null));
        var stopʗ1 = stop;
        defer(stopʗ1, ref ᒐ);
        var (v, ok) = next();
        return fmt.Sprint(v, ok);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
    var seq2ʗ1 = seq2;
    @try("iter.Pull2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => { GoFrame ᒐ = default; try {
        var (next, stop) = iter.Pull2((seq2ʗ1 is {} fnᴛ2 ? new iter.Seq2<@string, array<nint>>(fnᴛ2) : null));
        var stopʗ2 = stop;
        defer(stopʗ2, ref ᒐ);
        var (_, v, ok) = next();
        return fmt.Sprint(v, ok);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });

    var m1 = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    var m1ʗ1 = m1;
    @try("maps.Equal miss", [GoFunc("main.func15")] () => fmt.Sprint(maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1ʗ1, GoReflect.WithMapElemDims(new map<@string, array<nint>>{["b"] = array<nint>([1, 2])}, 2))));
    var m1ʗ2 = m1;
    @try("maps.Equal hit", [GoFunc("main.func16")] () => fmt.Sprint(maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1ʗ2, GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2))));
    var tʗ5 = t;
    @try("var zero", [GoFunc("main.func17")] () => fmt.Sprint(tʗ5.Zero()));
    var tʗ6 = t;
    @try("map miss", [GoFunc("main.func18")] () => {
        var (v, ok) = tʗ6.Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    @try("empty map miss", [GoFunc("main.func19")] () => {
        var (v, ok) = NewTable<@string, array<nint>>().Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    @try("sized map miss", [GoFunc("main.func20")] () => {
        var sized = Ꮡ(new Table<@string, array<nint>>(m: GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2)));
        var (v, ok) = sized.Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    var tʗ7 = t;
    @try("cell map miss", [GoFunc("main.func21")] () => {
        var (v, ok) = tʗ7.GetCell((@string)"zz");
        return fmt.Sprint(v, ok);
    });
    var tʗ8 = t;
    @try("named result", [GoFunc("main.func22")] () => fmt.Sprint(tʗ8.Named()));
    var tʗ9 = t;
    @try("blank named result", [GoFunc("main.func23")] () => {
        var (ᴛ1, ᴛ2) = tʗ9.Blank();
        return fmt.Sprint(ᴛ1, ᴛ2);
    });
    var tʗ10 = t;
    @try("new", [GoFunc("main.func24")] () => fmt.Sprint(tʗ10.New().Value.Clone()));
    var tʗ11 = t;
    @try("address-taken zero", [GoFunc("main.func25")] () => fmt.Sprint(tʗ11.AddrZero()));
    var tʗ12 = t;
    @try("deferred named result", [GoFunc("main.func26")] () => fmt.Sprint(tʗ12.DeferNamed()));
    @try("struct zero", [GoFunc("main.func27")] () => fmt.Sprint(zeroCell<array<nint>>()));
    var stʗ2 = st;
    @try("empty stack pop", [GoFunc("main.func28")] () => {
        var (v, ok) = stʗ2.Pop();
        return fmt.Sprint(v, ok);
    });
    @try("closed channel", [GoFunc("main.func29")] () => {
        var (v, ok) = drained(array<nint>([1, 2]));
        return fmt.Sprint(v, ok);
    });
    @try("closed channel, nothing sent", [GoFunc("main.func30")] () => {
        var (v, ok) = drained<array<nint>>();
        return fmt.Sprint(v, ok);
    });
    @try("closed channel, made with a length", [GoFunc("main.func31")] () => {
        var ch = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
        close(ch);
        return fmt.Sprint(receive(ch));
    });
    @try("closed channel, select", [GoFunc("main.func32")] () => {
        var ch = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
        close(ch);
        return fmt.Sprint(selected(ch.AsRecvOnly()));
    });
    var cʗ2 = c;
    @try("cache miss", [GoFunc("main.func33")] () => {
        var (v, ok) = cʗ2.Get((@string)"zz");
        return fmt.Sprint(v, ok);
    });

    @try("make([]T, n)", [GoFunc("main.func34")] () => fmt.Sprint((fill<array<nint>, ᴀ2>(2)).OrTypedNil(2L)));
    @try("[2]T", [GoFunc("main.func35")] () => fmt.Sprint(pairOf<array<nint>, ᴀ2>()));
    var tʗ13 = t;
    @try("method make([]T, n) element length (Go: 2)", [GoFunc("main.func36")] () => fmt.Sprint(len(tʗ13.Fill(2)[0])));
    var tʗ14 = t;
    @try("method [2]T element length (Go: 2)", [GoFunc("main.func37")] () => fmt.Sprint(len(tʗ14.PairOf()[0])));
    @try("function elements (Go: each [0 0])", [GoFunc("main.func38")] () => {
        var (ᴛ3, ᴛ4, ᴛ5, ᴛ6) = unreached<array<nint>, ᴀ2>();
        return fmt.Sprint(ᴛ3, ᴛ4, ᴛ5, ᴛ6);
    });

    fmt.Println("not reached in the conversion:", t.Zero());
}

} // end main_package

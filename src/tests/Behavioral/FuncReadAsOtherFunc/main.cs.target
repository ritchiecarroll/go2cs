namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using reflect = reflect_package;
using runtime = runtime_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct counts /*[]nuint*/;
partial struct tally /*map[@string, nint]*/;
partial struct list {
    internal nint n;
    internal slice<nint> of;
}
partial struct ulist {
    internal nuint n;
    internal slice<nuint> of;
}
partial struct span {
    internal nint lo, hi;
}
partial struct wide {
    internal int64 lo, hi;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);

    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static readonly ж<Func<uint16, uintptr>> Ꮡword = new StaticBox<Func<uint16, uintptr>>([GoFunc("init.func1")] (uint16 key) => (uintptr)key * 3);
internal static ref Func<uint16, uintptr> word => ref ((StaticBox<Func<uint16, uintptr>>)Ꮡword).ValueSlot;
internal static readonly ж<Func<uint32, uintptr>> Ꮡdword = new StaticBox<Func<uint32, uintptr>>([GoFunc("init.func2")] (uint32 key) => (uintptr)key * 5);
internal static ref Func<uint32, uintptr> dword => ref ((StaticBox<Func<uint32, uintptr>>)Ꮡdword).ValueSlot;
internal static readonly ж<Func<uint64, uintptr>> Ꮡqword = new StaticBox<Func<uint64, uintptr>>([GoFunc("init.func3")] (uint64 key) => (uintptr)(key >> 1) + 7);
internal static ref Func<uint64, uintptr> qword => ref ((StaticBox<Func<uint64, uintptr>>)Ꮡqword).ValueSlot;
internal static readonly ж<Func<float32, uintptr>> Ꮡreal4 = new StaticBox<Func<float32, uintptr>>([GoFunc("init.func4")] (float32 key) => (uintptr)Δmath.Float32bits(key));
internal static ref Func<float32, uintptr> real4 => ref ((StaticBox<Func<float32, uintptr>>)Ꮡreal4).ValueSlot;
[GoLazy] partial class lazyᴛreal8 { internal static readonly ж<Func<float64, uintptr>> Ꮡreal8 = new StaticBox<Func<float64, uintptr>>([GoFunc("init.func5")] (float64 key) => (uintptr)(Δmath.Float64bits(key) >> 3)); }
internal static ref Func<float64, uintptr> real8 => ref ((StaticBox<Func<float64, uintptr>>)Ꮡreal8).ValueSlot;
[GoLazy] partial class lazyᴛpair { internal static readonly ж<Func<complex64, uintptr>> Ꮡpair = new StaticBox<Func<complex64, uintptr>>([GoFunc("init.func6")] (complex64 key) => trunc<uintptr>(real(key) * 10F + imag(key))); }
internal static ref Func<complex64, uintptr> pair => ref ((StaticBox<Func<complex64, uintptr>>)Ꮡpair).ValueSlot;

partial interface key<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~int | ~uint | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~complex64
    // Derived operators: +, -, *, /, ==, !=
}

partial struct id /*num:int64*/;

partial struct table<K>
    where K : /* key */ IAdditionOperators<K, K, K>, ISubtractionOperators<K, K, K>, IMultiplyOperators<K, K, K>, IDivisionOperators<K, K, K>, IIncrementOperators<K>, IDecrementOperators<K>, IUnaryNegationOperators<K, K>, IEqualityOperators<K, K, bool>, new()
{
    internal Func<K, uintptr> hash;
}

internal static ж<table<K>> newTable<K>()
    where K : /* key */ IAdditionOperators<K, K, K>, ISubtractionOperators<K, K, K>, IMultiplyOperators<K, K, K>, IDivisionOperators<K, K, K>, IIncrementOperators<K>, IDecrementOperators<K>, IUnaryNegationOperators<K, K>, IEqualityOperators<K, K, bool>, new()
{
    var t = Ꮡ(new table<K>());

    switch (((any)(@new<K>().ValueSlot)).type()) {
    case int16 _:
    case uint16 _: {
        t.hash = (Ꮡword.Reinterpret<Func<uint16, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }
    case int32 _:
    case uint32 _: {
        t.hash = (Ꮡdword.Reinterpret<Func<uint32, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }
    case float32: {
        t.hash = (Ꮡreal4.Reinterpret<Func<float32, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }
    case float64: {
        t.hash = (Ꮡreal8.Reinterpret<Func<float64, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }
    case complex64: {
        t.hash = (Ꮡpair.Reinterpret<Func<complex64, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }
    default: {
        t.hash = (Ꮡqword.Reinterpret<Func<uint64, uintptr>, Func<K, uintptr>>()).ValueSlot;
        break;
    }}

    return t;
}

partial struct half {
    internal int32 lo, hi;
}

partial struct pair32 {
    internal uint32 x;
    internal int32 y;
}

partial struct name /*@string*/;

partial struct item {
    internal @string name;
    internal nint n;
}

partial struct other {
    internal @string text;
    internal nint count;
}

internal delegate uintptr hashFunc(uint64 _);

partial struct counter {
    internal nint n;
}

internal static nint add(this ref counter c, nint by) {
    c.n += by;
    return c.n;
}

partial struct hooks {
    internal nint id;
    internal Func<uint64, uintptr> call;
}

internal static partial void keyed() {
    @try("int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func1")] () => {
        fmt.Println(newTable<nint>().hash(-9), newTable<nint>().hash(40));
    });
    @try("uint", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func2")] () => {
        fmt.Println(newTable<nuint>().hash((nuint)1 << 63));
    });
    @try("int16", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func3")] () => {
        fmt.Println(newTable<int16>().hash((int16)(-1)));
    });
    @try("int32", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func4")] () => {
        fmt.Println(newTable<int32>().hash(-2));
    });
    @try("uint64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func5")] () => {
        fmt.Println(newTable<uint64>().hash(12));
    });
    @try("uintptr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func6")] () => {
        fmt.Println(newTable<uintptr>().hash(14));
    });
    @try("float32", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func7")] () => {
        fmt.Println(newTable<float32>().hash(1.25F));
    });
    @try("float64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func8")] () => {
        fmt.Println(newTable<float64>().hash(-1.25D));
    });
    @try("complex64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func9")] () => {
        fmt.Println(newTable<complex64>().hash(3F + 4F.i()));
    });
    @try("id", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keyed.func10")] () => {
        fmt.Println(newTable<id>().hash(20));
    });
}

internal static partial void shapes() {
    @try("a struct for a struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func1")] () => {
        ref var f = ref heap<Func<half, int32>>([GoFunc("shapes.func1.1")] (half h) => h.lo * 100 + h.hi, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<half, int32>, Func<pair32, uint32>>()).ValueSlot;
        fmt.Println(g(new pair32(5, 7)));
    });
    @try("results", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func2")] () => {
        ref var f = ref heap<Func<int8, int64, (int32, float64, error)>>([GoFunc("shapes.func2.1")] (int32, float64, error) (int8 a, int64 b) => ((int32)a, (float64)b / 2D, default), out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<int8, int64, (int32, float64, error)>, Func<uint8, uint64, (uint32, float64, error)>>()).ValueSlot;
        var (x, y, err) = g(255, 9);
        fmt.Println(x, y, err);
    });
    @try("no parameter", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func3")] () => {
        nint n = 0;
        ref var f = ref heap<Func<nint>>([GoFunc("shapes.func3.1")] () => {
            n--;
            return n;
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<nint>, Func<nuint>>()).ValueSlot;
        fmt.Println(g(), g(), n);
    });
    @try("no result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func4")] () => {
        ref var got = ref heap<slice<uint32>>(out var Ꮡgot);
        ref var f = ref heap<Action<uint32>>([GoFunc("shapes.func4.1")] (uint32 v) => {
            Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, v);
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Action<uint32>, Action<int32>>()).ValueSlot;
        g(-1);
        g(3);
        fmt.Println(Ꮡgot.ValueSlot);
    });
    @try("the same type by name", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func5")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("shapes.func5.1")] (uint64 v) => (uintptr)v + 1, out var Ꮡf);
        ref var g = ref heap<hashFunc>((Ꮡf.Reinterpret<Func<uint64, uintptr>, hashFunc>()).ValueSlot, out var Ꮡg);
        var h = (Ꮡg.Reinterpret<hashFunc, Func<uint64, uintptr>>()).ValueSlot;
        fmt.Println(g(1), h(2));
    });
    @try("a string among them", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func6")] () => {
        ref var f = ref heap<Func<@string, uint32, @string>>([GoFunc("shapes.func6.1")] @string (@string s, uint32 v) => fmt.Sprint(s, v), out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<@string, uint32, @string>, Func<@string, int32, @string>>()).ValueSlot;
        fmt.Println(g("v", -1));
    });
    @try("a defined string", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func7")] () => {
        ref var f = ref heap<Func<name, slice<nint>, name>>([GoFunc("shapes.func7.1")] (name n, slice<nint> all) => n + ((name)fmt.Sprint(all)), out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<name, slice<nint>, name>, Func<@string, slice<nint>, @string>>()).ValueSlot;
        fmt.Println(g("n", [1, 2]));
    });
    @try("slices", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func8")] () => {
        ref var f = ref heap<Func<slice<nint>, bool, slice<nint>>>([GoFunc("shapes.func8.1")] (slice<nint> sΔ1, bool grow) => {
            foreach (var i in range(len(sΔ1))) {
                sΔ1[i] *= 2;
            }
            if (grow) {
                return append(sΔ1, (nint)9);
            }
            return sΔ1[..1];
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<slice<nint>, bool, slice<nint>>, Func<slice<nuint>, bool, counts>>()).ValueSlot;
        var s = new slice<nuint>(2, 3);
        (s[0], s[1]) = (1, 2);
        var r = g(s, true);
        r[0]++;
        fmt.Println(s, r, s[..3], len(r), cap(r), g(default, true), g(s, false));
    });
    @try("floats by their bits", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func9")] () => {
        ref var f = ref heap<Func<slice<float64>, float64>>([GoFunc("shapes.func9.1")] (slice<float64> s) => s[0], out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<slice<float64>, float64>, Func<slice<uint64>, float64>>()).ValueSlot;
        fmt.Println(g([0x3ff8000000000000UL]));
    });
    @try("structs with a slice", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func10")] () => {
        ref var f = ref heap<Func<list, list>>([GoFunc("shapes.func10.1")] (list lΔ1) => {
            lΔ1.of[0]++;
            lΔ1.n = -lΔ1.n;
            return lΔ1;
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<list, list>, Func<ulist, ulist>>()).ValueSlot;
        var l = new ulist(5, [7]);
        var r = g(l);
        fmt.Println(l, (nint)r.n, r.of);
    });
    @try("many results", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func11")] () => {
        ref var f = ref heap<Func<span, @string, float32, bool, (int8, slice<nint>, map<@string, nint>, float64, span, bool, ж<span>)>>([GoFunc("shapes.func11.1")] (span pʗp, @string s, float32 x, bool bΔ1) => {
            ref var p = ref heap(pʗp, out var Ꮡp);
            return ((int8)p.lo, slice<nint>([p.hi]), new map<@string, nint>{[s] = 1}, (float64)x, p, !bΔ1, Ꮡp);
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<span, @string, float32, bool, (int8, slice<nint>, map<@string, nint>, float64, span, bool, ж<span>)>, Func<wide, @string, float32, bool, (int8, slice<nuint>, tally, float64, wide, bool, @unsafe.Pointer)>>()).ValueSlot;
        var (a, b, c, d, e, i, j) = g(new wide(3, 4), "s", 1.5F, true);
        fmt.Println(a, b, c, d, e, i, ~@unsafe.Pointer.To<span>(j));
    });
    @try("pointers", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func12")] () => {
        ref var f = ref heap<Func<ж<item>, nint>>([GoFunc("shapes.func12.1")] (ж<item> p) => {
            p.n++;
            return p.n + len(p.name);
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<ж<item>, nint>, Func<@unsafe.Pointer, nint>>()).ValueSlot;
        var h = (Ꮡf.Reinterpret<Func<ж<item>, nint>, Func<ж<other>, nint>>()).ValueSlot;
        ref var i = ref heap<item>(out var Ꮡi);
        i = new item("abc", 1);
        ref var o = ref heap<other>(out var Ꮡo);
        o = new other("wxyz", 10);
        var evalᴛ1 = g(@unsafe.Pointer.FromPinnedBox(Ꮡi));
        var evalᴛ2 = h(Ꮡo);
        fmt.Println(evalᴛ1, i, evalᴛ2, o);
    });
    @try("a pointer for unsafe.Pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func13")] () => {
        ref var f = ref heap<Func<@unsafe.Pointer, nint>>([GoFunc("shapes.func13.1")] (@unsafe.Pointer p) => ~@unsafe.Pointer.To<nint>(p), out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<@unsafe.Pointer, nint>, Func<ж<nint>, nint>>()).ValueSlot;
        ref var n = ref heap<nint>(61, out var Ꮡn);
        fmt.Println(g(Ꮡn));
    });
    @try("a method value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func14")] () => {
        var c = Ꮡ(new counter());
        
        var cʗ1 = c;
        ref var f = ref heap<Func<nint, nint>>([GoWrapper("(*counter).add-fm")] (nint p1) => cʗ1.add(p1), out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<nint, nint>, Func<nuint, nuint>>()).ValueSlot;
        g(4);
        fmt.Println(g(5), c.n);
    });
    @try("nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func15")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>(out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>()).ValueSlot;
        fmt.Println(g == nil);
        g(1);
    });
    @try("a panic inside", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("shapes.func16")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("shapes.func16.1")] uintptr (uint64 v) => {
            throw panic(fmt.Sprint("in f ", v));
        }, out var Ꮡf);
        (Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>()).ValueSlot(8);
    });
}

internal static partial void variables() {
    @try("a pointer kept", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func1")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("variables.func1.1")] (uint64 v) => (uintptr)v, out var Ꮡf);
        var p = Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>();
        fmt.Println(p.ValueSlot(5));
        f = [GoFunc("variables.func1.2")] (uint64 v) => (uintptr)v * 2;
        fmt.Println(p.ValueSlot(5));
        fmt.Println((p.Reinterpret<Func<nint, uintptr>, Func<uint64, uintptr>>()).ValueSlot(6));
    });
    @try("a field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func2")] () => {
        ref var h = ref heap<hooks>(new hooks(1, [GoFunc("variables.func2.1")] (uint64 v) => (uintptr)v + 30), out var Ꮡh);
        var g = (Ꮡh.Ꮡcall.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>()).ValueSlot;
        fmt.Println(g(3));
    });
    @try("an element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func3")] () => {
        var all = slice<Func<uint64, uintptr>>([default, qword]);
        var g = (Ꮡ(all, 1).Reinterpret<Func<uint64, uintptr>, Func<id, uintptr>>()).ValueSlot;
        fmt.Println(g(100));
    });
    @try("a store", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func4")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("variables.func4.1")] uintptr (uint64 v) => (uintptr)(1), out var Ꮡf);
        @unsafe.Pointer.StoreFunc(@unsafe.Pointer.FromPinnedBox(Ꮡf), [GoFunc("variables.func4.2")] (nint v) => (uintptr)(v * -2));
        fmt.Println(f(18446744073709551612UL));
    });
    @try("a store through a pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func5")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("variables.func5.1")] uintptr (uint64 v) => (uintptr)(1), out var Ꮡf);
        @unsafe.Pointer e = @unsafe.Pointer.FromPinnedBox(Ꮡf);
        @unsafe.Pointer.StoreFunc(e, [GoFunc("variables.func5.2")] (nint v) => (uintptr)(v * -3));
        fmt.Println(f(18446744073709551612UL), (@unsafe.Pointer.To<Func<nint, uintptr>>(e)).ValueSlot(-5));
    });
    @try("a store into a field and an element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func6")] () => {
        ref var h = ref heap<hooks>(new hooks(1, default), out var Ꮡh);
        var all = slice<Func<uint64, uintptr>>([default, qword]);
        @unsafe.Pointer.StoreFunc(@unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡcall), [GoFunc("variables.func6.1")] (nint v) => (uintptr)(v * -4));
        @unsafe.Pointer.StoreFunc(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 0)), [GoFunc("variables.func6.2")] (nint v) => (uintptr)(v * -5));
        var evalᴛ1 = h.call(18446744073709551612UL);
        var evalᴛ2 = all[0](18446744073709551612UL);
        var evalᴛ3 = all[1](4);
        fmt.Println(h.id, evalᴛ1, evalᴛ2, evalᴛ3);
    });
    @try("a store of nil", [GoFunc("variables.func7")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("variables.func7.1")] uintptr (uint64 v) => (uintptr)(1), out var Ꮡf);
        var p = Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>();
        global::go.golib.HeaderStore.StoreSlot<Func<nint, uintptr>>(p, default);
        fmt.Println(f == nil);
    });
    @try("a store kept", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func8")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([GoFunc("variables.func8.1")] uintptr (uint64 v) => (uintptr)(1), out var Ꮡf);
        var p = Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>();
        global::go.golib.HeaderStore.StoreSlot(p, [GoFunc("variables.func8.2")] (nint v) => (uintptr)(v + 1));
        fmt.Println(f(5), p.ValueSlot(6));
        f = default;
        fmt.Println(p.ValueSlot == nil);
    });
    @try("the caller", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func9")] () => {
        ref var f = ref heap<Func<uint64, uintptr>>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func9.1")] (uint64 v) => {
            var (_, @file, line, ok) = runtime.Caller(1);
            return (uintptr)line * 10 + (uintptr)len(@file.slice(len(@file) - 7)) + new map<bool, uintptr>{[true] = 1}[ok];
        }, out var Ꮡf);
        var g = (Ꮡf.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>()).ValueSlot;
        fmt.Println(g(1));
        fmt.Println(runtime.FuncForPC(reflect.ValueOf((g).OrTypedNilFunc()).Pointer()).Name() == runtime.FuncForPC(reflect.ValueOf((f).OrTypedNilFunc()).Pointer()).Name());
        fmt.Println(reflect.ValueOf((g).OrTypedNilFunc()).Call(slice<reflect.Value>([reflect.ValueOf((nint)3)]))[0].Uint() > 0);
    });
    @try("passed on", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func10")] () => {
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variables.func10.1")] uintptr apply(Func<int32, uintptr> f, int32 v) => f(v);
        fmt.Println(apply((Ꮡdword.Reinterpret<Func<uint32, uintptr>, Func<int32, uintptr>>()).ValueSlot, 9));
    });
}

internal static partial void shared() {
    var p = Ꮡqword.Reinterpret<Func<uint64, uintptr>, Func<nint, uintptr>>();
    var sums = new slice<uintptr>(8);

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);

    foreach (var g in range(len(sums))) {
        Ꮡwg.Add(1);

        var pʗ1 = p;
        var sumsʗ1 = sums;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("shared.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);

            foreach (var i in range(1000)) {
                var evalᴛ1 = pʗ1.ValueSlot(i);
                var evalᴛ2 = (Ꮡqword.Reinterpret<Func<uint64, uintptr>, Func<id, uintptr>>()).ValueSlot((id)(int64)i);
                var evalᴛ3 = newTable<int32>();
                var evalᴛ4 = evalᴛ3.hash((int32)i);
                sumsʗ1[g] += evalᴛ1 + evalᴛ2 + evalᴛ4;
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }

    Ꮡwg.Wait();
    fmt.Println(sums);
}

internal static partial void main() {
    keyed();
    shapes();
    variables();
    shared();
}

} // end main_package

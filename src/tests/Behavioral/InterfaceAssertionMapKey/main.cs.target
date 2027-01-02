namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using Δsync = sync_package;

partial class main_package {

partial interface Object {
    @string Name();
}

partial interface dependency :
    Object
{
    void isDependency();
}

partial struct myVar {
    internal @string n;
}

internal static @string Name(this ref myVar o) { return o.n; }
internal static void isDependency(this ref myVar o) { }

partial struct myConst {
    internal @string n;
}

internal static @string Name(this myConst o) { return o.n; }
internal static void isDependency(this myConst o) { }

partial struct myFunc {
    internal @string n;
}

internal static @string Name(this ref myFunc o) { return o.n; }

internal static partial void main() {
    var objMap = new map<Object, nint>();
    objMap[new myVarжObject(Ꮡ(new myVar("var-a")))] = 1;
    objMap[new myVarжObject(Ꮡ(new myVar("var-b")))] = 2;
    objMap[new myConst("const-c")] = 4;
    objMap[new myConst("const-d")] = 8;
    objMap[new myFuncжObject(Ꮡ(new myFunc("func-e")))] = 16;

    var M = new map<dependency, bool>();
    foreach (var (obj, _) in objMap) {
        var (objΔ1, _) = obj._<dependency>(ᐧ); if (objΔ1 != nil) {
            M[objΔ1] = true;
        }
    }
    fmt.Println("objMap:", len(objMap), "M:", len(M));

    nint hits = 0;
    nint sum = 0;
    foreach (var (d, _) in M) {
        var (v, ok) = objMap[d, ꟷ];
        if (!ok) {
            fmt.Println("MISS:", d.Name());
            continue;
        }
        hits++;
        sum += v;
    }
    fmt.Println("hits:", hits, "sum:", sum);

    foreach (var (d, _) in M) {
        Object o = d;
        var (_, ok) = objMap[o, ꟷ]; if (!ok) {
            fmt.Println("MISS after re-widening:", d.Name());
        }
    }

    foreach (var (obj, _) in objMap) {
        var (d, ok) = obj._<dependency>(ᐧ);
        if (!ok) {
            continue;
        }
        if (!AreEqual(((Object)d), obj)) {
            fmt.Println("IDENTITY LOST:", obj.Name());
        }
    }
    fmt.Println("done");
    syncMapKeys();
}

internal static nint /*n*/ count(ж<Δsync.Map> m) {
    nint n = default;

    m.Range([GoFunc("count.func1")] (any k, any v) => {
        n++;
        return true;
    });
    return n;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void syncMapKeys() {
    var (c, d) = (Ꮡ(new myVar("c")), Ꮡ(new myVar("c")));
    Object i = new myVarжObject(c);
    dependency n = new myVarжdependency(c);

    ref var m = ref heap(new Δsync.Map(), out var Ꮡm);
    Ꮡm.Store(c.OrTypedNil(), "alice");
    var (a, ok) = Ꮡm.Load(i);
    var (_, other) = Ꮡm.Load(d.OrTypedNil());
    fmt.Println("load:", a, ok, other);
    (a, ok) = Ꮡm.LoadOrStore(n, "bob");
    fmt.Println("load or store:", a, ok);
    (a, ok) = Ꮡm.Swap(i, "carol");
    fmt.Println("swap:", a, ok, count(Ꮡm));
    Ꮡm.Delete(n);
    fmt.Println("left after delete:", count(Ꮡm));

    Ꮡm.Store(i, (nint)1);
    (a, ok) = Ꮡm.LoadAndDelete(c.OrTypedNil());
    fmt.Println("load and delete:", a, ok, count(Ꮡm));

    for (nint j = 0; j < 5; j++) {
        Ꮡm.Store(Ꮡ(new myVar(fmt.Sprint(j))), j);
    }
    Ꮡm.Range([GoFunc("syncMapKeys.func1")] (any k, any v) => {
        Ꮡm.Delete(k._<Object>());
        return true;
    });
    fmt.Println("left after range:", count(Ꮡm));

    Ꮡm.Store("k", c.OrTypedNil());
    fmt.Println("cas:", Ꮡm.CompareAndSwap("k", d.OrTypedNil(), (nint)0), Ꮡm.CompareAndSwap("k", i, c.OrTypedNil()), Ꮡm.CompareAndDelete("k", n));
    Ꮡm.Store("k", (nint)1);
    fmt.Println("cas other type:", Ꮡm.CompareAndSwap("k", slice<nint>([1]), (nint)2), Ꮡm.CompareAndDelete("k", slice<nint>([1])));
    Ꮡm.Store("k", slice<nint>([1]));
    @try("cas on a slice", [GoFunc("syncMapKeys.func2")] () => {
        Ꮡm.CompareAndSwap("k", slice<nint>([1]), (nint)2);
    });
    Ꮡm.Delete("k");

    Ꮡm.Store(default, i);
    fmt.Println("nil key:", Ꮡm.CompareAndSwap(default, c.OrTypedNil(), (nint)1), Ꮡm.CompareAndDelete(default, (nint)1), count(Ꮡm));

    @try("store a slice key", [GoFunc("syncMapKeys.func3")] () => {
        Ꮡm.Store(slice<nint>([1]), (nint)1);
    });
    @try("load a map key", [GoFunc("syncMapKeys.func4")] () => {
        Ꮡm.Load(new map<@string, nint>{});
    });
    @try("delete a func key", [GoFunc("syncMapKeys.func5")] () => {
        Ꮡm.Delete([GoFunc("syncMapKeys.func5.1")] () => {
        });
    });

    var nan = (any)Δmath.NaN();
    Ꮡm.Store(nan, (nint)1);
    Ꮡm.Store(nan, (nint)2);
    (_, ok) = Ꮡm.Load(nan);
    var plain = new map<any, nint>{[nan] = 1};
    var (_, inMap) = plain[nan, ꟷ];
    fmt.Println("nan key:", ok, count(Ꮡm), inMap);
    Ꮡm.Store("v", nan);
    fmt.Println("nan value:", Ꮡm.CompareAndSwap("v", nan, (nint)1));
    keyTypes();
}

partial struct amount /*num:nint*/;
partial struct label /*@string*/;
partial struct ratio /*num:float64*/;

internal partial struct keyTypes_type /*dyn*/ {
    internal nint n;
}

internal partial struct keyTypes_typeᴛ1 /*dyn*/ {
    internal amount n;
}

internal static partial void keyTypes() {
    nint one = 1;
    var zero = 0.0D;
    @string a = "a";
    [GoFunc("keyTypes.func1")] slice<any> keys() => slice<any>([one, (amount)one, (int64)one, (int32)one, (uint8)one, true, (float64)one, (float32)one, (ratio)(float64)one, a, (label)a,
            zero, (ratio)zero, (rune)'a', complex(1D, 0D), array<nint>([one]), array<amount>([(amount)one]), new keyTypes_type(one), new keyTypes_typeᴛ1(1)]);
    var m = new map<any, nint>{};
    ref var s = ref heap<Δsync.Map>(out var Ꮡs);
    s = new Δsync.Map();
    foreach (var (i, k) in range(keys())) {
        m[k] = i;
        Ꮡs.Store(k, i);
    }
    nint right = 0;
    foreach (var (i, k) in range(keys())) {
        var (v, ok) = m[k, ꟷ];
        var (w, _) = Ꮡs.Load(k);
        if (ok && v == i && AreEqual(w, ((any)i))) {
            right++;
        }
    }
    var negative = Δmath.Copysign(zero, -1D);
    var (_, two) = m[one + 1, ꟷ];
    var (_, b) = m[((label)(@string)"b"), ꟷ];
    fmt.Println("key types:", len(m), count(Ꮡs), right, m[negative], m[((ratio)negative)], two, b);
}

} // end main_package

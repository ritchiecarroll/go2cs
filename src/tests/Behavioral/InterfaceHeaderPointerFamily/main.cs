namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static any /*i*/ packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);

    global::go.golib.HeaderStore.Store(Ꮡi.Reinterpret<any, eface>(), new eface(rtype: rtype, data: data));
    return i;
}

internal static @unsafe.Pointer dataOf(any obj) {
    return unpackEFace(obj).data;
}

internal static @unsafe.Pointer wordAt(@unsafe.Pointer ptr) {
    return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(ptr));
}

partial struct pair {
    public nint A;
    internal @string b;
}

public partial struct kind /*num:nint*/;

public static @string String(this kind k) { return fmt.Sprintf("kind(%d)"u8, (nint)k); }

partial struct result {
    public kind Type;
    public any Value;
}

partial struct nested {
    /*embed*/ internal result result;
    internal @string more;
}

partial struct listed {
    internal array<kind> kinds = new(2);
    internal @string more;
}

partial struct tags /*map[@string, nint]*/;

partial struct tagged {
    internal tags tags;
    internal @string more;
}

partial struct pointed {
    internal ж<pair> p;
    internal @string more;
}

internal static partial void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    fmt.Printf("%s: %s\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_cell /*dyn*/ {
    internal @string name;
    internal @unsafe.Pointer p;
}

internal static void main() {
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    ref var n = ref heap<nint>(42, out var Ꮡn);
    ref var s = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡs);
    ref var p = ref heap<pair>(new pair(A: 3, b: "x"), out var Ꮡp);
    var (mt, it, st, pt) = (reflect.TypeOf(m), reflect.TypeOf(n), reflect.TypeOf(s), reflect.TypeOf(p));

    var mtʗ1 = mt;
    @try("NewAt map via unsafe.Pointer(&m)", [GoFunc("main.func1")] () => fmt.Sprint(reflect.NewAt(mtʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡm)).Elem().Interface()));
    var mtʗ2 = mt;
    @try("NewAt map via Data of &m", [GoFunc("main.func2")] () => fmt.Sprint(reflect.NewAt(mtʗ2, dataOf(Ꮡm)).Elem().Interface()));
    var itʗ1 = it;
    @try("NewAt int via Data of &n", [GoFunc("main.func3")] () => fmt.Sprint(reflect.NewAt(itʗ1, dataOf(Ꮡn)).Elem().Interface()));
    var stʗ1 = st;
    @try("NewAt slice via Data of &s", [GoFunc("main.func4")] () => fmt.Sprint(reflect.NewAt(stʗ1, dataOf(Ꮡs)).Elem().Interface()));
    var ptʗ1 = pt;
    @try("NewAt struct via Data of &p", [GoFunc("main.func5")] () => fmt.Sprint(reflect.NewAt(ptʗ1, dataOf(Ꮡp)).Elem().Field(0).Interface()));
    var mtʗ3 = mt;
    @try("NewAt map via Data of reflect.New", [GoFunc("main.func6")] () => {
        var v = reflect.New(mtʗ3);
        v.Elem().Set(reflect.ValueOf(Ꮡm.ValueSlot));
        return fmt.Sprint(reflect.NewAt(mtʗ3, dataOf(v.Interface())).Elem().Interface());
    });
    var mtʗ4 = mt;
    @try("NewAt map write via Data of &m", [GoFunc("main.func7")] () => {
        reflect.NewAt(mtʗ4, dataOf(Ꮡm)).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf((nint)2));
        return fmt.Sprint(Ꮡm.ValueSlot);
    });
    var itʗ2 = it;
    @try("NewAt int write via Data of &n", [GoFunc("main.func8")] () => {
        reflect.NewAt(itʗ2, dataOf(Ꮡn)).Elem().SetInt(7);
        return fmt.Sprint(Ꮡn.Value);
    });
    var stʗ2 = st;
    @try("NewAt slice write via Data of &s", [GoFunc("main.func9")] () => {
        reflect.NewAt(stʗ2, dataOf(Ꮡs)).Elem().Index(1).SetInt(9);
        return fmt.Sprint(Ꮡs.ValueSlot);
    });
    var mtʗ5 = mt;
    @try("NewAt map via Addr().UnsafePointer()", [GoFunc("main.func10")] () => fmt.Sprint(reflect.NewAt(mtʗ5, reflect.ValueOf(Ꮡm).Elem().Addr().UnsafePointer()).Elem().Interface()));

    @unsafe.Pointer intPtr = unpackEFace(Ꮡn).rtype;
    @try("pack *int from Value.UnsafePointer", [GoFunc("main.func11")] () => {
        var q = packEFace(intPtr, reflect.ValueOf(Ꮡn).UnsafePointer())._<ж<nint>>();
        return fmt.Sprint(q == Ꮡn, q.Value);
    });
    var itʗ3 = it;
    @try("pack *int from New(int).UnsafePointer", [GoFunc("main.func12")] () => {
        var v = reflect.New(itʗ3);
        v.Elem().SetInt(5);
        var q = packEFace(intPtr, v.UnsafePointer())._<ж<nint>>();
        var evalᴛ1 = v.Interface();
        return fmt.Sprint(q.Value, q == evalᴛ1._<ж<nint>>());
    });
    @try("pack *pair from Field Addr().UnsafePointer", [GoFunc("main.func13")] () => {
        var pp = Ꮡp;
        var evalᴛ2 = unpackEFace(pp.OrTypedNil());
        var evalᴛ3 = reflect.ValueOf(pp.OrTypedNil());
        var evalᴛ4 = evalᴛ3.Elem();
        var evalᴛ5 = evalᴛ4.Addr();
        var evalᴛ6 = evalᴛ5.UnsafePointer();
        var q = packEFace(evalᴛ2.rtype, evalᴛ6)._<ж<pair>>();
        return fmt.Sprint(q == pp, q.A);
    });

    @try("pack *int with nil Data", [GoFunc("main.func14")] () => {
        var v = packEFace(intPtr, nil);
        var (q, ok) = v._<ж<nint>>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), ok, q == nil);
    });
    @try("pack *pair with nil Data", [GoFunc("main.func15")] () => {
        var v = packEFace(unpackEFace(Ꮡp).rtype, nil);
        return fmt.Sprint(reflect.TypeOf(v), v._<ж<pair>>() == nil);
    });

    @unsafe.Pointer rtypeWord = unpackEFace(reflect.TypeOf((nint)0)).rtype;
    @try("pack *rtype over int's type word", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => {
        var t = packEFace(rtypeWord, unpackEFace((nint)42).rtype)._<reflect.Type>();
        return fmt.Sprint(t.String(), " ", AreEqual(t, reflect.TypeOf((nint)0)), " ", new map<reflect.Type, bool>{[reflect.TypeOf((nint)0)] = true}[t]);
    });
    @try("pack *rtype over *int's type word", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => packEFace(rtypeWord, unpackEFace(Ꮡn).rtype)._<reflect.Type>().String());
    @try("pack *rtype over a map's type word", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => {
        var t = packEFace(rtypeWord, unpackEFace(Ꮡm.ValueSlot).rtype)._<reflect.Type>();
        return fmt.Sprint(t.String(), " ", t.Kind(), " ", t.Key(), " ", t.Elem());
    });

    @unsafe.Pointer u = @unsafe.Pointer.FromPinnedBox(Ꮡn);
    @try("UnsafePointer of an unsafe.Pointer Value", [GoFunc("main.func19")] () => {
        @unsafe.Pointer got = reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)).UnsafePointer();
        @unsafe.Pointer w = u;
        var c = new main_cell("x", u);
        return fmt.Sprint(got == u, " ", reflect.ValueOf(@unsafe.Pointer.OrTypedNil(w)).UnsafePointer() == w, " ", got == c.p, " ", ~@unsafe.Pointer.To<nint>(got) == Ꮡn.Value);
    });

    @try("unsafe.Pointer rebuilt after %p", [GoFunc("main.func20")] () => {
        _ = fmt.Sprintf("%p"u8, @unsafe.Pointer.OrTypedNil(u));
        @unsafe.Pointer q = (@unsafe.Pointer)(uintptr)u;
        return fmt.Sprint(q == u, " ", new map<@unsafe.Pointer, nint>{[u] = 7}[q], " ", ~@unsafe.Pointer.To<nint>(q) == Ꮡn.Value);
    });
    @try("UnsafePointer of a field's address", [GoFunc("main.func21")] () => {
        @unsafe.Pointer b = @unsafe.Pointer.FromPinnedBox(Ꮡp.Ꮡb);
        @unsafe.Pointer got = reflect.ValueOf(@unsafe.Pointer.OrTypedNil(b)).UnsafePointer();
        return fmt.Sprint(got == b, " ", got == @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡp), /* unsafe.Offsetof(p.b) */ (uintptr)8));
    });

    @unsafe.Pointer kindWord = unpackEFace((kind)0).rtype;
    ref var r = ref heap<result>(new result(Type: 2, Value: (@string)"v"), out var Ꮡr);
    @try("pack a struct's address under its first field's type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => {
        @string first = fmt.Sprint(packEFace(kindWord, @unsafe.Pointer.FromPinnedBox(Ꮡr)));
        Ꮡr.Value.Type = 3;
        return fmt.Sprint(first, " ", packEFace(kindWord, @unsafe.Pointer.FromPinnedBox(Ꮡr))._<fmt.Stringer>().String());
    });
    @try("pack a nested first field", [GoFunc("main.func23")] () => fmt.Sprint(packEFace(kindWord, @unsafe.Pointer.FromPinnedBox(Ꮡ(new nested(result: Ꮡr.Value, more: "m"))))));
    @try("pack a slice element's first field", [GoFunc("main.func24")] () => {
        var rs = slice<result>([new(Type: 5), new(Type: 6)]);
        return fmt.Sprint(packEFace(kindWord, @unsafe.Pointer.FromPinnedBox(Ꮡ(rs, 1))));
    });
    @try("pack an array first field, and its first element", [GoFunc("main.func25")] () => {
        ref var l = ref heap<listed>(new listed(kinds: array<kind>([7, 8])), out var Ꮡl);
        return fmt.Sprint(packEFace(kindWord, @unsafe.Pointer.FromPinnedBox(Ꮡl)), " ", packEFace(unpackEFace(l.kinds.Clone()).rtype, @unsafe.Pointer.FromPinnedBox(Ꮡl)));
    });
    @try("pack a map first field", [GoFunc("main.func26")] () => {
        ref var t = ref heap<tagged>(new tagged(tags: new tags(new map<@string, nint>{["a"] = 1})), out var Ꮡt);
        var evalᴛ7 = unpackEFace(t.tags);
        var evalᴛ8 = wordAt(@unsafe.Pointer.FromPinnedBox(Ꮡt));

        var ᴛ1 = fmt.Sprint(packEFace(evalᴛ7.rtype, evalᴛ8)._<tags>()["a"]);
        System.GC.KeepAlive(Ꮡt);
        return ᴛ1;
    });
    @try("pack a pointer first field", [GoFunc("main.func27")] () => {
        ref var q = ref heap<pointed>(new pointed(p: Ꮡp), out var Ꮡq);
        var evalᴛ9 = unpackEFace(q.p.OrTypedNil());
        var evalᴛ10 = wordAt(@unsafe.Pointer.FromPinnedBox(Ꮡq));

        var ᴛ2 = fmt.Sprint(packEFace(evalᴛ9.rtype, evalᴛ10)._<ж<pair>>() == Ꮡp);
        System.GC.KeepAlive(Ꮡq);
        return ᴛ2;
    });
}

} // end main_package

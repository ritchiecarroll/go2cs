namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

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

partial struct pair {
    public nint A;
    internal @string b;
}

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%s: %s\n"u8, name, evalᴛ1);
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
    @try("NewAt map via Data of &m", [GoFunc("main.func2")] () => {
        var evalᴛ1 = dataOf(Ꮡm);
        return fmt.Sprint(reflect.NewAt(mtʗ2, evalᴛ1).Elem().Interface());
    });
    var itʗ1 = it;
    @try("NewAt int via Data of &n", [GoFunc("main.func3")] () => {
        var evalᴛ2 = dataOf(Ꮡn);
        return fmt.Sprint(reflect.NewAt(itʗ1, evalᴛ2).Elem().Interface());
    });
    var stʗ1 = st;
    @try("NewAt slice via Data of &s", [GoFunc("main.func4")] () => {
        var evalᴛ3 = dataOf(Ꮡs);
        return fmt.Sprint(reflect.NewAt(stʗ1, evalᴛ3).Elem().Interface());
    });
    var ptʗ1 = pt;
    @try("NewAt struct via Data of &p", [GoFunc("main.func5")] () => {
        var evalᴛ4 = dataOf(Ꮡp);
        return fmt.Sprint(reflect.NewAt(ptʗ1, evalᴛ4).Elem().Field(0).Interface());
    });
    var mtʗ3 = mt;
    @try("NewAt map via Data of reflect.New", [GoFunc("main.func6")] () => {
        var v = reflect.New(mtʗ3);
        v.Elem().Set(reflect.ValueOf(Ꮡm.ValueSlot));
        var evalᴛ5 = v.Interface();
        var evalᴛ6 = dataOf(evalᴛ5);
        return fmt.Sprint(reflect.NewAt(mtʗ3, evalᴛ6).Elem().Interface());
    });
    var mtʗ4 = mt;
    @try("NewAt map write via Data of &m", [GoFunc("main.func7")] () => {
        var evalᴛ7 = dataOf(Ꮡm);
        reflect.NewAt(mtʗ4, evalᴛ7).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf((nint)2));
        return fmt.Sprint(Ꮡm.ValueSlot);
    });
    var itʗ2 = it;
    @try("NewAt int write via Data of &n", [GoFunc("main.func8")] () => {
        var evalᴛ8 = dataOf(Ꮡn);
        reflect.NewAt(itʗ2, evalᴛ8).Elem().SetInt(7);
        return fmt.Sprint(Ꮡn.Value);
    });
    var stʗ2 = st;
    @try("NewAt slice write via Data of &s", [GoFunc("main.func9")] () => {
        var evalᴛ9 = dataOf(Ꮡs);
        reflect.NewAt(stʗ2, evalᴛ9).Elem().Index(1).SetInt(9);
        return fmt.Sprint(Ꮡs.ValueSlot);
    });
    var mtʗ5 = mt;
    @try("NewAt map via Addr().UnsafePointer()", [GoFunc("main.func10")] () => {
        var evalᴛ10 = reflect.ValueOf(Ꮡm);
        var evalᴛ11 = evalᴛ10.Elem();
        var evalᴛ12 = evalᴛ11.Addr();
        var evalᴛ13 = evalᴛ12.UnsafePointer();
        return fmt.Sprint(reflect.NewAt(mtʗ5, evalᴛ13).Elem().Interface());
    });

    @unsafe.Pointer intPtr = unpackEFace(Ꮡn).rtype;
    @try("pack *int from Value.UnsafePointer", [GoFunc("main.func11")] () => {
        var evalᴛ14 = reflect.ValueOf(Ꮡn);
        var evalᴛ15 = evalᴛ14.UnsafePointer();
        var q = packEFace(intPtr, evalᴛ15)._<ж<nint>>();
        return fmt.Sprint(q == Ꮡn, q.Value);
    });
    var itʗ3 = it;
    @try("pack *int from New(int).UnsafePointer", [GoFunc("main.func12")] () => {
        var v = reflect.New(itʗ3);
        v.Elem().SetInt(5);
        var evalᴛ16 = v.UnsafePointer();
        var q = packEFace(intPtr, evalᴛ16)._<ж<nint>>();
        var evalᴛ17 = v.Interface();
        return fmt.Sprint(q.Value, q == evalᴛ17._<ж<nint>>());
    });
    @try("pack *pair from Field Addr().UnsafePointer", [GoFunc("main.func13")] () => {
        var pp = Ꮡp;
        var evalᴛ18 = unpackEFace(pp.OrTypedNil());
        var evalᴛ19 = reflect.ValueOf(pp.OrTypedNil());
        var evalᴛ20 = evalᴛ19.Elem();
        var evalᴛ21 = evalᴛ20.Addr();
        var evalᴛ22 = evalᴛ21.UnsafePointer();
        var q = packEFace(evalᴛ18.rtype, evalᴛ22)._<ж<pair>>();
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
    @try("pack *rtype over int's type word", [GoFunc("main.func16")] () => {
        var evalᴛ23 = unpackEFace((nint)42);
        var t = packEFace(rtypeWord, evalᴛ23.rtype)._<reflect.Type>();
        return fmt.Sprint(t.String(), " ", AreEqual(t, reflect.TypeOf((nint)0)), " ", new map<reflect.Type, bool>{[reflect.TypeOf((nint)0)] = true}[t]);
    });
    @try("pack *rtype over *int's type word", [GoFunc("main.func17")] () => {
        var evalᴛ24 = unpackEFace(Ꮡn);
        return packEFace(rtypeWord, evalᴛ24.rtype)._<reflect.Type>().String();
    });
    @try("pack *rtype over a map's type word", [GoFunc("main.func18")] () => {
        var evalᴛ25 = unpackEFace(Ꮡm.ValueSlot);
        var t = packEFace(rtypeWord, evalᴛ25.rtype)._<reflect.Type>();
        return fmt.Sprint(t.String(), " ", t.Kind(), " ", t.Key(), " ", t.Elem());
    });

    @unsafe.Pointer u = @unsafe.Pointer.FromPinnedBox(Ꮡn);
    @try("UnsafePointer of an unsafe.Pointer Value", [GoFunc("main.func19")] () => {
        @unsafe.Pointer got = reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)).UnsafePointer();
        @unsafe.Pointer w = u;
        var c = new main_cell("x", u.Value);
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
}

} // end main_package

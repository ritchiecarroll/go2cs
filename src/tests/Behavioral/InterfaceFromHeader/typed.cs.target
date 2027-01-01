namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 48, Align = 8), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct rtype {
    [FieldOffset(0)] internal uintptr size;
    [FieldOffset(8)] internal array5<uintptr> rest;
}

partial struct emptyInterface {
    internal ж<rtype> typ;
    internal @unsafe.Pointer ptr;
}

partial struct opaque {
    internal ж<EmptyStruct> _type;
    internal @unsafe.Pointer data;
}

partial struct words {
    internal @unsafe.Pointer typ, ptr;
}

partial struct rec {
    public nint A;
    public @string B;
}

internal static @string String(this ref rec r) { return r.B; }

partial struct named /*@string*/;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println("panic", r);
        }
    }, ref ᒐ);
    fmt.Print(name, " ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<rtype> typeOf(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, emptyInterface>()).typ;
}

internal static @unsafe.Pointer ptrOf(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, emptyInterface>()).ptr;
}

internal static any make1(ж<rtype> t, @unsafe.Pointer p) {
    return ~Ꮡ(new emptyInterface(typ: t, ptr: p)).Reinterpret<emptyInterface, any>();
}

partial struct decoder {
    internal ж<rtype> typ;
    internal Action<@unsafe.Pointer> f;
}

internal static any /*v*/ face(this ref decoder d, @unsafe.Pointer p) {
    ref var v = ref heap<any>(out var Ꮡv);

    var e = Ꮡv.Reinterpret<any, emptyInterface>();
    e.typ = d.typ;
    global::go.golib.HeaderStore.Commit(e);
    e.ptr = p;
    global::go.golib.HeaderStore.Commit(e);
    return v;
}

internal static void typed() {
    var r = Ꮡ(new rec(1, "one"));
    var t = typeOf(r.OrTypedNil());
    var tʗ1 = t;
    @try("same", [GoFunc("typed.func1")] () => {
        fmt.Println(tʗ1 == typeOf(Ꮡ(new rec())), tʗ1 == typeOf(new rec()), tʗ1 != nil, typeOf(default) == nil, typeOf((nint)1) == typeOf((nint)2), typeOf((nint)1) == typeOf("a"));
    });
    var rʗ1 = r;
    @try("key", [GoFunc("typed.func2")] () => {
        var mΔ1 = new map<ж<rtype>, @string>{[typeOf((nint)1)] = "int", [typeOf(rʗ1.OrTypedNil())] = "rec", [typeOf((named)(@string)""u8)] = "named"};
        var evalᴛ1 = typeOf((nint)5);
        var evalᴛ2 = Ꮡ(new rec());
        var evalᴛ3 = typeOf(evalᴛ2);
        var evalᴛ4 = typeOf((named)(@string)"x");
        var evalᴛ5 = typeOf("");
        fmt.Println(mΔ1[evalᴛ1], mΔ1[evalᴛ3], mΔ1[evalᴛ4], mΔ1[evalᴛ5] == "", len(mΔ1));
    });
    var rʗ2 = r;
    var tʗ2 = t;
    @try("number", [GoFunc("typed.func3")] () => {
        fmt.Println((uintptr)tʗ2 == (uintptr)typeOf(rʗ2.OrTypedNil()), (uintptr)tʗ2 == (uintptr)typeOf((nint)1));
    });
    var rʗ3 = r;
    var tʗ3 = t;
    @try("pointer", [GoFunc("typed.func4")] () => {
        var v = make1(tʗ3, @unsafe.Pointer.FromPinnedBox(rʗ3));
        fmt.Println(v._<ж<rec>>() == rʗ3, v);
    });
    ref var n = ref heap<nint>(7, out var Ꮡn);
    @try("int", [GoFunc("typed.func5")] () => {
        fmt.Println(make1(typeOf((nint)0), @unsafe.Pointer.FromPinnedBox(Ꮡn))._<nint>());
    });
    @try("named", [GoFunc("typed.func6")] () => {
        ref var sΔ1 = ref heap<@string>("nn", out var ᏑsΔ1);
        fmt.Printf("%T\n"u8, make1(typeOf((named)(@string)""u8), @unsafe.Pointer.FromPinnedBox(ᏑsΔ1)));
    });
    ref var s = ref heap<slice<@string>>(slice<@string>(["a"]), out var Ꮡs);
    @try("slice", [GoFunc("typed.func7")] () => {
        fmt.Println(make1(typeOf(Ꮡs.ValueSlot), @unsafe.Pointer.FromPinnedBox(Ꮡs))._<slice<@string>>());
    });
    ref var x = ref heap<rec>(new rec(2, "two"), out var Ꮡx);
    var xʗ1 = x;
    @try("struct", [GoFunc("typed.func8")] () => {
        fmt.Println(make1(typeOf(xʗ1), ptrOf(xʗ1))._<rec>());
    });
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    @try("map", [GoFunc("typed.func9")] () => {
        fmt.Println(make1(typeOf(Ꮡm.ValueSlot), ~Ꮡ(@unsafe.Pointer.OfWordValue(Ꮡm.ValueSlot)))._<map<@string, nint>>());
    });
    @try("mapptr", [GoFunc("typed.func10")] () => {
        fmt.Println(make1(typeOf(Ꮡm.ValueSlot), ptrOf(Ꮡm.ValueSlot))._<map<@string, nint>>());
    });
    @try("nil", [GoFunc("typed.func11")] () => {
        fmt.Println(make1(nil, nil) == nil);
    });
    var rʗ4 = r;
    var tʗ4 = t;
    @try("fields", [GoFunc("typed.func12")] () => {
        var d = Ꮡ(new decoder(typ: tʗ4));
        fmt.Println(d.face(@unsafe.Pointer.FromPinnedBox(rʗ4))._<ж<rec>>() == rʗ4);
    });
    var rʗ5 = r;
    @try("opaque", [GoFunc("typed.func13")] () => {
        ref var v = ref heap<any>(out var Ꮡv);

        v = rʗ5.OrTypedNil();
        ref var o = ref heap<opaque>(~Ꮡv.Reinterpret<any, opaque>(), out var Ꮡo);
        var w = ~Ꮡo.Reinterpret<opaque, any>();
        fmt.Println(AreEqual(w, v), o._type != nil);
    });
    var rʗ6 = r;
    var tʗ5 = t;
    @try("reflect", [GoFunc("typed.func14")] () => {
        ref var rt = ref heap<reflect.Type>(reflect.TypeOf(rʗ6.OrTypedNil()), out var Ꮡrt);
        var tt = @unsafe.Pointer.To<rtype>((Ꮡrt.Reinterpret<reflect.Type, words>()).ptr);
        fmt.Println(tt == tʗ5, make1(tt, @unsafe.Pointer.FromPinnedBox(rʗ6))._<ж<rec>>() == rʗ6);
    });
    var xʗ2 = x;
    @try("new", [GoFunc("typed.func15")] () => {
        var rt = reflect.TypeOf(xʗ2);
        var p = reflect.New(rt);
        var v = make1(typeOf(p.Interface()), p.UnsafePointer());
        v._<ж<rec>>().A = 9;
        fmt.Println(p.Elem().Field(0).Int());
    });
    var rʗ7 = r;
    var tʗ6 = t;
    @try("store", [GoFunc("typed.func16")] () => {
        ref var h = ref heap(new emptyInterface(), out var Ꮡh);
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value = rʗ7.OrTypedNil();
        fmt.Println(h.typ == tʗ6, @unsafe.Pointer.To<rec>(h.ptr) == rʗ7);
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value = default;
        fmt.Println(h.typ == nil, h.ptr == nil);
    });
    @try("storewords", [GoFunc("typed.func17")] () => {
        ref var h = ref heap(new words(), out var Ꮡh);
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<words, any>()).Value = (nint)12;
        fmt.Println(~@unsafe.Pointer.To<nint>(h.ptr), ~Ꮡh.Reinterpret<words, any>());
    });
    var rʗ8 = r;
    var tʗ7 = t;
    @try("follow", [GoFunc("typed.func18")] () => {
        ref var h = ref heap<emptyInterface>(new emptyInterface(tʗ7, @unsafe.Pointer.FromPinnedBox(rʗ8)), out var Ꮡh);
        var p = Ꮡh.Reinterpret<emptyInterface, any>();
        fmt.Println((p.ValueSlot)._<ж<rec>>().A);
        h.ptr = @unsafe.Pointer.FromPinnedBox(Ꮡ(new rec(5, "five")));
        fmt.Println((p.ValueSlot)._<ж<rec>>().A);
        (h.typ, h.ptr) = (typeOf(Ꮡn.Value), @unsafe.Pointer.FromPinnedBox(Ꮡn));
        fmt.Println(p.ValueSlot);
    });
    var rʗ9 = r;
    var tʗ8 = t;
    @try("carried", [GoFunc("typed.func19")] () => {
        ref var h = ref heap<emptyInterface>(new emptyInterface(tʗ8, @unsafe.Pointer.FromPinnedBox(rʗ9)), out var Ꮡh);
        @unsafe.Pointer u = @unsafe.Pointer.FromPinnedBox(Ꮡh);
        fmt.Println((~@unsafe.Pointer.To<any>(u))._<ж<rec>>() == rʗ9);
    });
    var rʗ10 = r;
    var tʗ9 = t;
    @try("carriedwords", [GoFunc("typed.func20")] () => {
        ref var h = ref heap<words>(new words(@unsafe.Pointer.FromPinnedBox(tʗ9), @unsafe.Pointer.FromPinnedBox(rʗ10)), out var Ꮡh);
        fmt.Println(readAny(@unsafe.Pointer.FromPinnedBox(Ꮡh))._<ж<rec>>() == rʗ10);
    });
    @try("notpointer", [GoFunc("typed.func21")] () => {
        error e = fmt.Errorf("bad"u8);
        any v = e;
        fmt.Println(make1(typeOf(v), ptrOf(v)));
    });
    var xʗ3 = x;
    @try("size", [GoFunc("typed.func22")] () => {
        var evalᴛ6 = typeOf(xʗ3);
        var evalᴛ7 = typeOf(Ꮡn.Value);
        fmt.Println(evalᴛ6.size, evalᴛ7.size);
    });
}

internal static any readAny(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<any>(p); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object twoˢ = (@string)"two"u8;

internal partial struct stores_o /*dyn*/ {
    internal emptyInterface e;
}

internal static partial void stores() {
    @try("stores", [GoFunc("stores.func1")] () => {
        ref var h = ref heap(new emptyInterface(), out var Ꮡh);
        ref var g = ref heap(new emptyInterface(), out var Ꮡg);
        (global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value, global::go.golib.HeaderStore.Into(Ꮡg.Reinterpret<emptyInterface, any>()).Value) = ((nint)1, twoˢ);
        fmt.Println(~Ꮡh.Reinterpret<emptyInterface, any>(), ~Ꮡg.Reinterpret<emptyInterface, any>());
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value = new rec(6, "six");
        var evalᴛ1 = new rec();
        var evalᴛ2 = typeOf(evalᴛ1);
        fmt.Println(~Ꮡh.Reinterpret<emptyInterface, any>(), h.typ == evalᴛ2);
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value = (named)(@string)"n";
        var evalᴛ3 = typeOf((named)(@string)""u8);
        fmt.Println(h.typ == evalᴛ3);
        error e = fmt.Errorf("e"u8);
        global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value = e;
        fmt.Println(~Ꮡh.Reinterpret<emptyInterface, any>());
        (global::go.golib.HeaderStore.Into(Ꮡh.Reinterpret<emptyInterface, any>()).Value, _) = two();
        fmt.Println(~Ꮡh.Reinterpret<emptyInterface, any>());
        var k = slice<emptyInterface>([new(), new()]);
        global::go.golib.HeaderStore.Into(Ꮡ(k, 1).Reinterpret<emptyInterface, any>()).Value = (int8)3;
        fmt.Printf("%T\n"u8, ~Ꮡ(k, 1).Reinterpret<emptyInterface, any>());
        ref var o = ref heap(new stores_o(), out var Ꮡo);
        global::go.golib.HeaderStore.Into(Ꮡo.of(stores_o.Ꮡe).Reinterpret<emptyInterface, any>()).Value = (uint8)3;
        fmt.Printf("%T\n"u8, ~Ꮡo.of(stores_o.Ꮡe).Reinterpret<emptyInterface, any>());
    });
}

internal static (any, error) two() { return (3.5D, default); }

} // end main_package

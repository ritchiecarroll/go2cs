namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer kind, data;
}

internal static @unsafe.Pointer typ(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, eface>()).kind;
}

internal static @unsafe.Pointer word(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, eface>()).data;
}

[GoLazy] partial class lazyᴛreflectNames { internal static slice<test> reflectNames = [
    new("reflect.addReflectOff", testReflectAddReflectOff),
    new("reflect.add", testReflectAdd),
    new("reflect.toType", testReflectToType),
    new("reflect.mapassign", testReflectMapassign),
    new("reflect.mapassign0", testReflectMapassign0),
    new("reflect.ifaceE2I", testReflectIfaceE2I),
    new("reflect.makemap", testReflectMakemap),
    new("reflect.maplen", testReflectMaplen),
    new("reflect.mapaccess", testReflectMapaccess),
    new("reflect.mapiterinit", testReflectMapiterinit),
    new("reflect.mapiternext", testReflectMapiternext),
    new("reflect.mapiterkey", testReflectMapiterkey),
    new("reflect.mapiterelem", testReflectMapiterelem),
    new("reflect.unsafe_New", testReflectUnsafeNew),
    new("reflect.unsafe_NewArray", testReflectUnsafeNewArray),
    new("reflect.typedmemmove", testReflectTypedmemmove),
    new("reflect.typedslicecopy", testReflectTypedslicecopy),
    new("reflect.typedmemclr", testReflectTypedmemclr),
    new("reflect.typelinks", testReflectTypelinks),
    new("reflect.resolveNameOff", testReflectResolveNameOff),
    new("reflect.resolveTypeOff", testReflectResolveTypeOff),
    new("reflect.resolveTextOff", testReflectResolveTextOff),
    new("runtime.mapiterinit", testRuntimeMapiterinit),
    new("runtime.mapiternext", testRuntimeMapiternext),
    new("runtime.makemap", testRuntimeMakemap),
    new("runtime.mapaccess2", testRuntimeMapaccess2),
    new("runtime.mapdelete", testRuntimeMapdelete),
    new("runtime.mapaccess2_fast32", testRuntimeMapaccess2Fast32),
    new("runtime.mapaccess2_fast64", testRuntimeMapaccess2Fast64),
    new("runtime.mapaccess2_faststr", testRuntimeMapaccess2Faststr)
]; }

/*linkname*/ internal static partial int32 reflectAddReflectOff(@unsafe.Pointer ptr) {
    return global::go.runtime_package.reflect_addReflectOff(ptr);
}

internal static void testReflectAddReflectOff() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    fmt.Println(reflectAddReflectOff(@unsafe.Pointer.FromPinnedBox(Ꮡx)) < 0);
}

/*linkname*/ internal static partial @unsafe.Pointer reflectAdd(@unsafe.Pointer p, uintptr x, @string whySafe) {
    return reflect.GoLinknameAdd(p, (uintptr)x, whySafe);
}

internal static void testReflectAdd() {
    ref var a = ref heap<array<int32>>(array<int32>([1, 2]), out var Ꮡa);
    fmt.Println(~@unsafe.Pointer.To<int32>(reflectAdd(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<int32>(0)), 4, "x")));
}

/*linkname*/ internal static partial reflect.Type reflectToType(@unsafe.Pointer t) {
    return reflect.GoLinknameToType(t);
}

internal static void testReflectToType() {
    fmt.Println(reflectToType(typ((int32)1)));
}

/*linkname*/ internal static partial void reflectMapassign(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key, @unsafe.Pointer val) {
    reflect.GoLinknameMapassign(rtype, m, key, val);
}

internal static void testReflectMapassign() {
    var m = new map<@string, nint>{};
    ref var k = ref heap<@string>(out var Ꮡk);
    k = "a";
    ref var v = ref heap<nint>(out var Ꮡv);
    v = 5;
    reflectMapassign(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk), @unsafe.Pointer.FromPinnedBox(Ꮡv));
    fmt.Println(m);
}

/*linkname*/ internal static partial void reflectMapassign0(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key, @unsafe.Pointer val) {
    reflect.GoLinknameMapassign(rtype, m, key, val);
}

internal static void testReflectMapassign0() {
    var m = new map<@string, nint>{};
    ref var k = ref heap<@string>(out var Ꮡk);
    k = "a";
    ref var v = ref heap<nint>(out var Ꮡv);
    v = 5;
    reflectMapassign0(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk), @unsafe.Pointer.FromPinnedBox(Ꮡv));
    fmt.Println(m);
}

partial struct st /*num:nint*/;

internal static @string String(this st s) { return "st"; }

/*linkname*/ internal static partial void reflectIfaceE2I(@unsafe.Pointer rtype, any src, @unsafe.Pointer dst) {
    reflect.GoLinknameIfaceE2I(rtype, src, dst);
}

internal static partial void testReflectIfaceE2I() {
    ref var d = ref heap<fmt.Stringer>(out var Ꮡd);
    ref var t = ref heap<reflect.Type>(reflect.TypeOf((ж<fmt.Stringer>)nil).Elem(), out var Ꮡt);
    reflectIfaceE2I(word2Re2i(Ꮡt), (st)1, @unsafe.Pointer.FromPinnedBox(Ꮡd));
    fmt.Println(d);
}

internal static @unsafe.Pointer word2Re2i(ж<reflect.Type> t) { return (t.Reinterpret<reflect.Type, eface>()).data; }

/*linkname*/ internal static partial @unsafe.Pointer /*m*/ reflectMakemap(@unsafe.Pointer rtype, nint cap) {
    return reflect.GoLinknameMakemap(rtype, cap);
}

internal static void testReflectMakemap() {
    ref var p = ref heap<@unsafe.Pointer>(reflectMakemap(typ(new map<@string, nint>{}), 4), out var Ꮡp);
    var m = ~Ꮡp.Reinterpret<@unsafe.Pointer, map<@string, nint>>();
    m["a"] = 1;
    fmt.Println(m);
}

/*linkname*/ internal static partial nint reflectMaplen(@unsafe.Pointer m) {
    return reflect.GoLinknameMaplen(m);
}

internal static void testReflectMaplen() {
    fmt.Println(reflectMaplen(word(new map<@string, nint>{["a"] = 1, ["b"] = 2})), reflectMaplen(nil));
}

/*linkname*/ internal static partial @unsafe.Pointer /*val*/ reflectMapaccess(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key) {
    return reflect.GoLinknameMapaccess(rtype, m, key);
}

internal static void testReflectMapaccess() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var k = ref heap<@string>("a", out var Ꮡk);
    fmt.Println(~@unsafe.Pointer.To<nint>(reflectMapaccess(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk))));
    k = "z";
    fmt.Println(reflectMapaccess(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk)) == nil);
}

partial struct hiter {
    internal @unsafe.Pointer key, value;
    internal array<@unsafe.Pointer> rest = new(10);
}

/*linkname*/ internal static partial void reflectMapiterinit(@unsafe.Pointer rtype, @unsafe.Pointer m, ж<hiter> it) {
    reflect.GoLinknameMapiterinit(rtype, m, it, ref it.Value.key, ref it.Value.value);
}

internal static void testReflectMapiterinit() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    reflectMapiterinit(typ(m), word(m), Ꮡit);
    fmt.Println(~@unsafe.Pointer.To<@string>(it.key), ~@unsafe.Pointer.To<nint>(it.value));
}

/*linkname*/ internal static partial void reflectMapiternext(ж<hiter> it) {
    reflect.GoLinknameMapiternext(it, ref it.Value.key, ref it.Value.value);
}

internal static void testReflectMapiternext() {
    var m = new map<@string, nint>{["a"] = 7, ["b"] = 8};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    nint n = 0;
    for (reflectMapiterinit(typ(m), word(m), Ꮡit); it.key != nil; reflectMapiternext(Ꮡit)) {
        n += ~@unsafe.Pointer.To<nint>(it.value);
    }
    fmt.Println(n);
}

/*linkname*/ internal static partial @unsafe.Pointer reflectMapiterkey(ж<hiter> it) {
    return reflect.GoLinknameMapiterkey(it);
}

internal static void testReflectMapiterkey() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    reflectMapiterinit(typ(m), word(m), Ꮡit);
    fmt.Println(~@unsafe.Pointer.To<@string>(reflectMapiterkey(Ꮡit)));
}

/*linkname*/ internal static partial @unsafe.Pointer reflectMapiterelem(ж<hiter> it) {
    return reflect.GoLinknameMapiterelem(it);
}

internal static void testReflectMapiterelem() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    reflectMapiterinit(typ(m), word(m), Ꮡit);
    fmt.Println(~@unsafe.Pointer.To<nint>(reflectMapiterelem(Ꮡit)));
}

/*linkname*/ internal static partial @unsafe.Pointer reflectUnsafeNew(@unsafe.Pointer rtype) {
    return reflect.GoLinknameUnsafeNew(rtype);
}

internal static void testReflectUnsafeNew() {
    var p = @unsafe.Pointer.To<nint>(reflectUnsafeNew(typ((nint)1)));
    p.Value += 3;
    fmt.Println(p.Value);
}

/*linkname*/ internal static partial @unsafe.Pointer reflectUnsafeNewArray(@unsafe.Pointer rtype, nint length) {
    return reflect.GoLinknameUnsafeNewArray(rtype, length);
}

internal static void testReflectUnsafeNewArray() {
    @unsafe.Pointer p = reflectUnsafeNewArray(typ((nint)1), 3);
    var s = @unsafe.Slice(@unsafe.Pointer.To<nint>(p), 3);
    s[2] = 4;
    fmt.Println(s);
}

/*linkname*/ internal static partial void reflectTypedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    reflect.GoLinknameTypedmemmove(rtype, dst, src);
}

internal static void testReflectTypedmemmove() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "x";
    ref var b = ref heap<@string>(out var Ꮡb);
    b = "y";
    reflectTypedmemmove(typ(a), @unsafe.Pointer.FromPinnedBox(Ꮡa), @unsafe.Pointer.FromPinnedBox(Ꮡb));
    fmt.Println(a, b);
}

partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len, Cap;
}

/*linkname*/ internal static partial nint reflectTypedslicecopy(@unsafe.Pointer elemType, sliceHeader dst, sliceHeader src) {
    return reflect.GoLinknameTypedslicecopy(elemType, dst.Data, dst.Len, src.Data, src.Len);
}

internal static void testReflectTypedslicecopy() {
    ref var a = ref heap<slice<@string>>(out var Ꮡa);
    a = new slice<@string>(2);
    ref var b = ref heap<slice<@string>>(out var Ꮡb);
    b = slice<@string>(["x", "y", "z"]);
    nint n = reflectTypedslicecopy(typ(""), ~Ꮡa.Reinterpret<slice<@string>, sliceHeader>(), ~Ꮡb.Reinterpret<slice<@string>, sliceHeader>());
    fmt.Println(n, a);
}

/*linkname*/ internal static partial void reflectTypedmemclr(@unsafe.Pointer typ, @unsafe.Pointer dst) {
    reflect.GoLinknameTypedmemclr(typ, dst);
}

internal static void testReflectTypedmemclr() {
    ref var a = ref heap<@string>("x", out var Ꮡa);
    reflectTypedmemclr(typ(a), @unsafe.Pointer.FromPinnedBox(Ꮡa));
    fmt.Printf("%q\n"u8, a);
}

/*linkname*/ internal static partial (slice<@unsafe.Pointer> sections, slice<slice<int32>> offset) reflectTypelinks() {
    var (ᴛ1, ᴛ2) = reflect.GoLinknameTypelinks();
    return (ᴛ1, ᴛ2);
}

internal static void testReflectTypelinks() {
    var (a, b) = reflectTypelinks();
    fmt.Println(len(a) == len(b));
}

internal static @unsafe.Pointer reflectResolveNameOff(@unsafe.Pointer ptrInModule, int32 off) {
    throw panic("go2cs: reflectResolveNameOff pulls reflect.resolveNameOff through //go:linkname, and go2cs has no body for it: a .NET type has no offsets into the tables of a Go program");
}

internal static void testReflectResolveNameOff() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        reflectResolveNameOff(nil, 0);
    }
}

internal static @unsafe.Pointer reflectResolveTypeOff(@unsafe.Pointer rtype, int32 off) {
    throw panic("go2cs: reflectResolveTypeOff pulls reflect.resolveTypeOff through //go:linkname, and go2cs has no body for it: a .NET type has no offsets into the tables of a Go program");
}

internal static void testReflectResolveTypeOff() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        reflectResolveTypeOff(nil, 0);
    }
}

internal static @unsafe.Pointer reflectResolveTextOff(@unsafe.Pointer rtype, int32 off) {
    throw panic("go2cs: reflectResolveTextOff pulls reflect.resolveTextOff through //go:linkname, and go2cs has no body for it: a .NET type has no offsets into the tables of a Go program");
}

internal static void testReflectResolveTextOff() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        reflectResolveTextOff(nil, 0);
    }
}

/*linkname*/ internal static partial void runtimeMapiterinit(@unsafe.Pointer t, @unsafe.Pointer m, ж<hiter> it) {
    reflect.GoLinknameMapiterinit(t, m, it, ref it.Value.key, ref it.Value.value);
}

internal static void testRuntimeMapiterinit() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    runtimeMapiterinit(typ(m), word(m), Ꮡit);
    fmt.Println(~@unsafe.Pointer.To<@string>(it.key), ~@unsafe.Pointer.To<nint>(it.value));
}

/*linkname*/ internal static partial void runtimeMapiternext(ж<hiter> it) {
    reflect.GoLinknameMapiternext(it, ref it.Value.key, ref it.Value.value);
}

internal static void testRuntimeMapiternext() {
    var m = new map<@string, nint>{["a"] = 7, ["b"] = 8};
    ref var it = ref heap(new hiter(), out var Ꮡit);
    nint n = 0;
    for (runtimeMapiterinit(typ(m), word(m), Ꮡit); it.key != nil; runtimeMapiternext(Ꮡit)) {
        n += ~@unsafe.Pointer.To<nint>(it.value);
    }
    fmt.Println(n);
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeMakemap(@unsafe.Pointer typ, nint size, @unsafe.Pointer h) {
    return reflect.GoLinknameRuntimeMakemap(typ, size, h);
}

internal static void testRuntimeMakemap() {
    ref var p = ref heap<@unsafe.Pointer>(runtimeMakemap(typ(new map<@string, nint>{}), 4, nil), out var Ꮡp);
    var m = ~Ꮡp.Reinterpret<@unsafe.Pointer, map<@string, nint>>();
    m["a"] = 1;
    fmt.Println(m);
}

/*linkname*/ internal static partial (@unsafe.Pointer val, bool ok) runtimeMapaccess2(@unsafe.Pointer typ, @unsafe.Pointer m, @unsafe.Pointer key) {
    var (ᴛ1, ᴛ2) = reflect.GoLinknameMapaccess2(typ, m, key);
    return (ᴛ1, ᴛ2);
}

internal static void testRuntimeMapaccess2() {
    var m = new map<@string, nint>{["a"] = 7};
    ref var k = ref heap<@string>("a", out var Ꮡk);
    var (v, ok) = runtimeMapaccess2(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk));
    fmt.Println(~@unsafe.Pointer.To<nint>(v), ok);
    k = "z";
    (v, ok) = runtimeMapaccess2(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk));
    fmt.Println(ok);
}

/*linkname*/ internal static partial void runtimeMapdelete(@unsafe.Pointer t, @unsafe.Pointer m, @unsafe.Pointer k) {
    reflect.GoLinknameMapdelete(t, m, k);
}

internal static void testRuntimeMapdelete() {
    var m = new map<@string, nint>{["a"] = 1, ["b"] = 2};
    ref var k = ref heap<@string>("a", out var Ꮡk);
    runtimeMapdelete(typ(m), word(m), @unsafe.Pointer.FromPinnedBox(Ꮡk));
    fmt.Println(m);
}

/*linkname*/ internal static partial (@unsafe.Pointer val, bool ok) runtimeMapaccess2Fast32(@unsafe.Pointer typ, @unsafe.Pointer m, uint32 key) {
    var (ᴛ1, ᴛ2) = reflect.GoLinknameMapaccess2Fast32(typ, m, key);
    return (ᴛ1, ᴛ2);
}

internal static void testRuntimeMapaccess2Fast32() {
    var m = new map<uint32, nint>{[3] = 7};
    var (v, ok) = runtimeMapaccess2Fast32(typ(m), word(m), 3);
    fmt.Println(~@unsafe.Pointer.To<nint>(v), ok);
}

/*linkname*/ internal static partial (@unsafe.Pointer val, bool ok) runtimeMapaccess2Fast64(@unsafe.Pointer typ, @unsafe.Pointer m, uint64 key) {
    var (ᴛ1, ᴛ2) = reflect.GoLinknameMapaccess2Fast64(typ, m, key);
    return (ᴛ1, ᴛ2);
}

internal static void testRuntimeMapaccess2Fast64() {
    var m = new map<uint64, nint>{[3] = 7};
    var (v, ok) = runtimeMapaccess2Fast64(typ(m), word(m), 3);
    fmt.Println(~@unsafe.Pointer.To<nint>(v), ok);
}

/*linkname*/ internal static partial (@unsafe.Pointer val, bool ok) runtimeMapaccess2Faststr(@unsafe.Pointer typ, @unsafe.Pointer m, @string key) {
    var (ᴛ1, ᴛ2) = reflect.GoLinknameMapaccess2Faststr(typ, m, key);
    return (ᴛ1, ᴛ2);
}

internal static void testRuntimeMapaccess2Faststr() {
    var m = new map<@string, nint>{["a"] = 7};
    var (v, ok) = runtimeMapaccess2Faststr(typ(m), word(m), "a");
    fmt.Println(~@unsafe.Pointer.To<nint>(v), ok);
}

} // end main_package

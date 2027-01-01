namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct plainHeader {
    internal @unsafe.Pointer typ;
    internal @unsafe.Pointer ptr;
}

partial struct plainWords {
    internal @unsafe.Pointer typ, ptr;
}

partial struct itabHeader {
    internal @unsafe.Pointer itab;
    internal @unsafe.Pointer ptr;
}

partial struct item {
    public nint A;
    public @string B;
}

internal static @string String(this ref item r) { return r.B; }

internal static @unsafe.Pointer plainTypeOf(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, plainHeader>()).typ;
}

internal static any plainMake(@unsafe.Pointer t, @unsafe.Pointer p) {
    return ~Ꮡ(new plainHeader(typ: t, ptr: p)).Reinterpret<plainHeader, any>();
}

internal static void plain() {
    var r = Ꮡ(new item(1, "one"));
    @unsafe.Pointer t = plainTypeOf(r.OrTypedNil());
    var rʗ1 = r;
    @try("pointer", [GoFunc("plain.func1")] () => {
        var v = plainMake(t, @unsafe.Pointer.FromPinnedBox(rʗ1));
        fmt.Println(v._<ж<item>>() == rʗ1, v);
    });
    var rʗ2 = r;
    @try("var", [GoFunc("plain.func2")] () => {
        ref var h = ref heap<plainHeader>(new plainHeader(t, @unsafe.Pointer.FromPinnedBox(rʗ2)), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<plainHeader, any>();
        fmt.Println(v._<ж<item>>() == rʗ2);
    });
    var rʗ3 = r;
    @try("words", [GoFunc("plain.func3")] () => {
        ref var h = ref heap<plainWords>(new plainWords(t, @unsafe.Pointer.FromPinnedBox(rʗ3)), out var Ꮡh);
        var v = (Ꮡh.Reinterpret<plainWords, any>()).ValueSlot;
        fmt.Println(v._<ж<item>>() == rʗ3);
    });
    ref var n = ref heap<nint>(7, out var Ꮡn);
    @try("int", [GoFunc("plain.func4")] () => {
        fmt.Println(plainMake(plainTypeOf((nint)0), @unsafe.Pointer.FromPinnedBox(Ꮡn))._<nint>());
    });
    ref var s = ref heap<slice<@string>>(slice<@string>(["a"]), out var Ꮡs);
    @try("slice", [GoFunc("plain.func5")] () => {
        fmt.Println(plainMake(plainTypeOf(Ꮡs.ValueSlot), @unsafe.Pointer.FromPinnedBox(Ꮡs))._<slice<@string>>());
    });
    ref var x = ref heap<item>(new item(2, "two"), out var Ꮡx);
    @try("struct", [GoFunc("plain.func6")] () => {
        fmt.Println(plainMake(plainTypeOf(Ꮡx.Value), @unsafe.Pointer.FromPinnedBox(Ꮡx))._<item>());
    });
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    @try("map", [GoFunc("plain.func7")] () => {
        fmt.Println(plainMake(plainTypeOf(Ꮡm.ValueSlot), ~Ꮡ(@unsafe.Pointer.OfWordValue(Ꮡm.ValueSlot)))._<map<@string, nint>>());
    });
    @try("nil", [GoFunc("plain.func8")] () => {
        fmt.Println(plainMake(nil, nil) == nil);
    });
    @try("nilptr", [GoFunc("plain.func9")] () => {
        var v = plainMake(t, nil);
        fmt.Println(v == nil, v._<ж<item>>() == nil);
    });
    var rʗ4 = r;
    @try("reflect", [GoFunc("plain.func10")] () => {
        ref var rt = ref heap<reflect.Type>(reflect.TypeOf(rʗ4.OrTypedNil()), out var Ꮡrt);
        @unsafe.Pointer tt = ((Ꮡrt.Reinterpret<reflect.Type, itabHeader>()).ptr);
        fmt.Println(tt == t, plainMake(tt, @unsafe.Pointer.FromPinnedBox(rʗ4))._<ж<item>>() == rʗ4);
    });
    var rʗ5 = r;
    @try("itab", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("plain.func11")] () => {
        ref var str = ref heap<fmt.Stringer>(out var Ꮡstr);

        str = new itemжStringer(rʗ5);
        ref var h = ref heap<itabHeader>(~Ꮡstr.Reinterpret<fmt.Stringer, itabHeader>(), out var Ꮡh);
        var q = Ꮡ(new item(3, "three"));
        h.ptr = @unsafe.Pointer.FromPinnedBox(q);
        var g = ~Ꮡh.Reinterpret<itabHeader, fmt.Stringer>();
        fmt.Println(g.String(), g._<ж<item>>() == q);
    });
    var rʗ6 = r;
    @try("itabfrom", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("plain.func12")] () => {
        ref var str = ref heap<fmt.Stringer>(out var Ꮡstr);

        str = new itemжStringer(rʗ6);
        var h = Ꮡstr.Reinterpret<fmt.Stringer, itabHeader>();
        var q = Ꮡ(new item(4, "four"));
        var g = ~Ꮡ(new itabHeader(h.itab, @unsafe.Pointer.FromPinnedBox(q))).Reinterpret<itabHeader, fmt.Stringer>();
        fmt.Println(g.String(), g._<ж<item>>() == q);
    });
}

internal static void main() {
    plain();
    typed();
    stores();
    forms();
}

} // end main_package

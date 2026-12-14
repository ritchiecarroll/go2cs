namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct node {
    internal nint kind;
    internal slice<byte> data;
    internal nint next;
    internal nint child;
}

internal static @unsafe.Pointer stride(@unsafe.Pointer ptr, uintptr size, nint offset) {
    return @unsafe.Add(ptr, (uintptr)((nint)size * offset));
}

partial struct rec {
    public nint ID;
    public slice<@string> Tags;
    public int64 N;
}

partial struct MyInt /*num:int64*/;

partial struct recDefined {
    public MyInt V;
    public slice<@string> Tags;
}

partial struct recPointer {
    public ж<nint> P;
    public slice<@string> Tags;
}

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len;
    public nint Cap;
}

partial struct pair {
    internal nint a;
    internal slice<nint> b;
}

partial struct pairFirst {
    internal slice<nint> b;
    internal nint a;
}

internal static @unsafe.Pointer add(@unsafe.Pointer p, uintptr x, @string whySafe) {
    return @unsafe.Add(p, x);
}

partial struct hiter {
    internal @unsafe.Pointer key;
    internal @unsafe.Pointer elem;
}

/*linkname*/ internal static partial void typedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    reflect.GoLinknameTypedmemmove(rtype, dst, src);
}

/*linkname*/ internal static partial @unsafe.Pointer /*m*/ makemap(@unsafe.Pointer rtype, nint cap) {
    return reflect.GoLinknameMakemap(rtype, cap);
}

/*linkname*/ internal static partial void mapiterinit(@unsafe.Pointer rtype, @unsafe.Pointer m, ж<hiter> it) {
    reflect.GoLinknameMapiterinit(rtype, m, it, ref it.Value.key, ref it.Value.elem);
}

internal static void pin(@string label, @string refusal, Func<(any, any)> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("pin.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (refusal != ""u8 && strings.Contains(s, refusal)) {
                fmt.Printf("%-52s ok\n"u8, label);
                return;
            }
            fmt.Printf("%-52s %s\n"u8, label, s);
        }
    }, ref ᒐ);
    var (got, want) = f();
    if (fmt.Sprint(got) != fmt.Sprint(want)) {
        fmt.Printf("%-52s WRONG: got %v, want %v\n"u8, label, got, want);
        return;
    }
    fmt.Printf("%-52s ok\n"u8, label);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void served(@string label, Func<(any, any)> f) { pin(label, "", f); }

internal static @unsafe.Pointer dataOf(ж<any> p) { return (p.Reinterpret<any, eface>()).Value.data; }

internal static void main() {
    @string pointerWord = "unsafe.Pointer word: the slot is a native box over Go storage";

    var ns = slice<node>([new(kind: 1, child: 2), new(kind: 2, data: slice<byte>("x"u8)), new(kind: 3)]);
    var nsʗ1 = ns;
    served("go-toml stride to a later slice element", [GoFunc("main.func1")] () => {
        var n = Ꮡ(nsʗ1, 0);
        var c = @unsafe.Pointer.To<node>(stride(@unsafe.Pointer.FromPinnedBox(n), /* unsafe.Sizeof(node{}) */ (uintptr)48, n.child));
        return (c.kind, (nint)3);
    });

    ref var v = ref heap<any>(out var Ꮡv);

    v = new rec(ID: 41, Tags: ["a"], N: 7);
    var t = reflect.TypeOf(new rec());
    var (idOff, nOff) = (t.Field(0).Offset, t.Field(2).Offset);

    served("json-iterator int field read through *int64", [GoFunc("main.func2")] () => (~@unsafe.Pointer.To<int64>(add(dataOf(Ꮡv), idOff, "same as non-reflect &v.field")), (int64)41));
    served("boundary: the same int field read through *int", [GoFunc("main.func3")] () => (~@unsafe.Pointer.To<nint>(add(dataOf(Ꮡv), idOff, "same as non-reflect &v.field")), (nint)41));
    served("boundary: an int64 field read through *int64", [GoFunc("main.func4")] () => (~@unsafe.Pointer.To<int64>(add(dataOf(Ꮡv), nOff, "same as non-reflect &v.field")), (int64)7));

    ref var vd = ref heap<any>(out var Ꮡvd);

    vd = new recDefined(V: 9, Tags: ["a"]);
    served("json-iterator MyInt field read through *int64", [GoFunc("main.func5")] () => (~@unsafe.Pointer.To<int64>(add(dataOf(Ꮡvd), 0, "same as non-reflect &v.field")), (int64)9));
    served("boundary: the MyInt field read through *MyInt", [GoFunc("main.func6")] () => (~@unsafe.Pointer.To<MyInt>(add(dataOf(Ꮡvd), 0, "same as non-reflect &v.field")), (MyInt)9));

    ref var five = ref heap<nint>(5, out var Ꮡfive);
    ref var vp = ref heap<any>(out var Ꮡvp);

    vp = new recPointer(P: Ꮡfive, Tags: ["a"]);
    var pOff = reflect.TypeOf(new recPointer()).Field(0).Offset;
    pin("json-iterator pointer field read as unsafe.Pointer", pointerWord, [GoFunc("main.func7")] () => (~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(add(dataOf(Ꮡvp), pOff, "same as non-reflect &v.field")))), (nint)5));

    ref var vs = ref heap<any>(out var Ꮡvs);

    vs = slice<nint>([1, 2, 3]);
    served("json-iterator slice element through sliceHeader", [GoFunc("main.func8")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(dataOf(Ꮡvs));
        return (~@unsafe.Pointer.To<nint>(add(h.Data, 1 * /* unsafe.Sizeof(int(0)) */ (uintptr)8, "i < len")), (nint)2);
    });

    ref var vw = ref heap<any>(out var Ꮡvw);

    vw = slice<nint>([1, 2, 3]);
    pin("store through sliceHeader of an interface data word", "the view is read only", [GoFunc("main.func9")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(dataOf(Ꮡvw));
        h.Len = 1;
        return (len(Ꮡvw.ValueSlot._<slice<nint>>()), (nint)1);
    });

    pin("sliceHeader over the interface variable itself", "cannot read native memory as main.sliceHeader", [GoFunc("main.func10")] () => {
        var h = Ꮡvw.Reinterpret<any, sliceHeader>();
        return (h.Data == (Ꮡvw.Reinterpret<any, eface>()).Value.rtype, true);
    });

    var q = Ꮡ(new pair(a: 1, b: [7, 8, 9]));
    var bOff = /* unsafe.Offsetof(q.b) */ (uintptr)8;
    var qʗ1 = q;
    served("reflect2 slice field read at a non-zero offset", [GoFunc("main.func11")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(add(@unsafe.Pointer.FromPinnedBox(qʗ1), bOff, "same as non-reflect &v.field"));
        return (fmt.Sprint(h.Len, h.Cap, ~@unsafe.Pointer.To<nint>(h.Data)), (@string)"3 3 7");
    });
    var qʗ2 = q;
    served("reflect2 slice field header store", [GoFunc("main.func12")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(add(@unsafe.Pointer.FromPinnedBox(qʗ2), bOff, "same as non-reflect &v.field"));
        h.Len = 2;
        return (fmt.Sprint(len(qʗ2.b), cap(qʗ2.b), qʗ2.b), (@string)"2 3 [7 8]");
    });

    var qʗ3 = q;
    served("slice field through unsafe.Add and Offsetof", [GoFunc("main.func13")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(qʗ3), /* unsafe.Offsetof(q.b) */ (uintptr)8));
        var evalᴛ1 = add(h.Data, 1 * /* unsafe.Sizeof(int(0)) */ (uintptr)8, "i < len");
        return (fmt.Sprint(h.Len, h.Cap, ~@unsafe.Pointer.To<nint>(evalᴛ1)), (@string)"2 3 8");
    });

    var q0 = Ꮡ(new pairFirst(b: [4, 5], a: 6));
    var q0ʗ1 = q0;
    served("reflect2 slice field read at offset 0", [GoFunc("main.func14")] () => {
        var h = @unsafe.Pointer.To<sliceHeader>(add(@unsafe.Pointer.FromPinnedBox(q0ʗ1), 0, "same as non-reflect &v.field"));
        return (fmt.Sprint(h.Len, h.Cap, ~@unsafe.Pointer.To<nint>(h.Data)), (@string)"2 2 4");
    });
}

} // end main_package

namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct opaqueHeader {
    internal ж<EmptyStruct> typ;
    internal @unsafe.Pointer ptr;
}

partial struct faceWords {
    internal @unsafe.Pointer typ, ptr;
}

partial interface speaker {
    @string Speak();
}

partial struct dog {
    internal @string name;
    internal nint age;
}

internal static @string Speak(this ref dog d) { return d.name; }

partial struct cat /*@string*/;

internal static @string Speak(this cat c) { return (@string)c; }

partial struct holder {
    internal nint a;
    internal opaqueHeader e;
}

internal static any value(this ж<holder> Ꮡh) { return ~Ꮡh.Ꮡe.Reinterpret<opaqueHeader, any>(); }

partial struct pair<T> {
    internal ж<T> typ;
    internal @unsafe.Pointer ptr;
}

internal static any gen<T>(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    ref var q = ref heap<pair<T>>(~Ꮡv.Reinterpret<any, pair<T>>(), out var Ꮡq);
    return ~Ꮡq.Reinterpret<pair<T>, any>();
}

internal static map<ж<EmptyStruct>, @string> table = new map<ж<EmptyStruct>, @string>{};

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string tomˢ = "tom"u8;

internal static void forms() {
    var d = Ꮡ(new dog("rex", 3));
    ref var v = ref heap<any>(out var Ꮡv);

    v = d.OrTypedNil();
    var t = (Ꮡv.Reinterpret<any, opaqueHeader>()).typ;
    var dʗ1 = d;
    @try("speaker", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("forms.func1")] () => {
        ref var s = ref heap<speaker>(out var Ꮡs);

        s = new dogжspeaker(dʗ1);
        ref var w = ref heap<faceWords>(~Ꮡs.Reinterpret<speaker, faceWords>(), out var Ꮡw);
        Ꮡw.Value.ptr = @unsafe.Pointer.FromPinnedBox(Ꮡ(new dog("max", 1)));
        var r = ~Ꮡw.Reinterpret<faceWords, speaker>();
        fmt.Println(r.Speak());
        speaker c = ((cat)(@string)tomˢ);
        global::go.golib.HeaderStore.Into(Ꮡw.Reinterpret<faceWords, speaker>()).Value = c;
        fmt.Println((Ꮡw.Reinterpret<faceWords, speaker>()).Value.Speak());
    });
    var dʗ2 = d;
    var tʗ1 = t;
    @try("new", [GoFunc("forms.func2")] () => {
        var h = @new<opaqueHeader>();
        (h.typ, h.ptr) = (tʗ1, @unsafe.Pointer.FromPinnedBox(dʗ2));
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((~h.Reinterpret<opaqueHeader, any>())._<ж<dog>>() == dʗ2);
    });
    var dʗ3 = d;
    var tʗ2 = t;
    @try("holder", [GoFunc("forms.func3")] () => {
        var h = Ꮡ(new holder(1, new opaqueHeader(tʗ2, @unsafe.Pointer.FromPinnedBox(dʗ3))));
        fmt.Println(h.value()._<ж<dog>>() == dʗ3);
        h.e.ptr = @unsafe.Pointer.FromPinnedBox(Ꮡ(new dog("b", 2)));
        fmt.Println(h.value()._<ж<dog>>().name);
    });
    var dʗ4 = d;
    var tʗ3 = t;
    @try("slice", [GoFunc("forms.func4")] () => {
        var hs = slice<opaqueHeader>([new(tʗ3, @unsafe.Pointer.FromPinnedBox(dʗ4)), new()]);
        var vs = ~Ꮡ(hs, 0).Reinterpret<opaqueHeader, any>();
        fmt.Println(AreEqual(vs, Ꮡv.ValueSlot), ~Ꮡ(hs, 1).Reinterpret<opaqueHeader, any>());
    });
    var dʗ5 = d;
    @try("generic", [GoFunc("forms.func5")] () => {
        fmt.Println(gen<nint>((nint)7), gen<byte>((@string)"x"), gen<nint>(dʗ5.OrTypedNil())._<ж<dog>>() == dʗ5);
    });
    var tʗ4 = t;
    @try("table", [GoFunc("forms.func6")] () => {
        table[tʗ4] = "dog";
        fmt.Println(table[(Ꮡv.Reinterpret<any, opaqueHeader>()).typ]);
    });
    var dʗ6 = d;
    var tʗ5 = t;
    @try("switch", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("forms.func7")] () => {
        ref var h = ref heap<opaqueHeader>(new opaqueHeader(tʗ5, @unsafe.Pointer.FromPinnedBox(dʗ6)), out var Ꮡh);
        var switchᴛ1 = (~Ꮡh.Reinterpret<opaqueHeader, any>());
        switch (switchᴛ1.type()) {
        case {} Δx when Δx._<speaker>(out var x): {
            fmt.Println("speaker", x.Speak());
            break;
        }
        default: {
            var x = switchᴛ1;
            fmt.Println("other");
            break;
        }}
    });
    @try("copyvalue", [GoFunc("forms.func8")] () => {
        ref var n = ref heap<nint>(5, out var Ꮡn);
        ref var a = ref heap<any>(out var Ꮡa);

        a = n;
        ref var h = ref heap<opaqueHeader>(~Ꮡa.Reinterpret<any, opaqueHeader>(), out var Ꮡh);
        h.ptr = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        var b = ~Ꮡh.Reinterpret<opaqueHeader, any>();
        n = 6;
        var c = ~Ꮡh.Reinterpret<opaqueHeader, any>();
        fmt.Println(c, b != nil);
    });
    var dʗ7 = d;
    @try("sliceelem", [GoFunc("forms.func9")] () => {
        var vs = slice<any>([(nint)1, dʗ7.OrTypedNil(), (@string)"s"]);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(vs, 0));
        var q = ~@unsafe.Pointer.To<any>(@unsafe.Add(p, 16));
        fmt.Println(AreEqual(q, Ꮡv.ValueSlot));
    });
}

} // end main_package

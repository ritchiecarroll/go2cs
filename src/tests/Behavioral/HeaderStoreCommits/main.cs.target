namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len;
    public nint Cap;
}

partial struct stringHeader {
    public @unsafe.Pointer Data;
    public nint Len;
}

partial struct numHeader {
    public uintptr Data;
    public nint Len;
    public nint Cap;
}

partial struct eface {
    internal @unsafe.Pointer rtype, data;
}

partial struct first {
    public slice<byte> B;
}

partial struct second {
    public int64 N;
    public slice<byte> B;
}

partial struct holder {
    internal ж<sliceHeader> h;
}

partial struct headerPointer /*ж<sliceHeader>*/;

partial struct numPointer /*ж<numHeader>*/;

partial struct embedded {
    /*embed*/ internal ж<sliceHeader> sliceHeader;
}

partial struct nested {
    /*embed*/ internal embedded embedded;
}

partial struct Δrecord {
    internal nint id;
    internal slice<byte> b;
    internal nint n;
}

partial struct recordView {
    internal nint id;
    internal sliceHeader h;
    internal nint n;
}

internal static readonly ж<@string> Ꮡgreeting = new StaticBox<@string>("good day");
internal static ref @string greeting => ref ((StaticBox<@string>)Ꮡgreeting).ValueSlot;

internal static slice<byte> /*b*/ stringBytes(ж<@string> s) {
    ref var b = ref heap<slice<byte>>(out var Ꮡb);

    var sh = s.Reinterpret<@string, reflect.StringHeader>();
    var bh = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    bh.Data = sh.Data;
    bh.Len = sh.Len;
    bh.Cap = sh.Len;
    return b;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<sliceHeader> header(ж<slice<byte>> b) { return b.Reinterpret<slice<byte>, sliceHeader>(); }

internal static @unsafe.Pointer dataWord(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (Ꮡv.Reinterpret<any, eface>()).data;
}

internal static @unsafe.Pointer add(@unsafe.Pointer p, uintptr offset) { return @unsafe.Add(p, offset); }

internal static void unsafeSet(@unsafe.Pointer ptr, @unsafe.Pointer val) { global::go.golib.HeaderStore.Copy(@unsafe.Pointer.To<sliceHeader>(ptr), @unsafe.Pointer.To<sliceHeader>(val)); }

internal static void setWhole(ж<sliceHeader> h, sliceHeader o) { global::go.golib.HeaderStore.Store(h, o); }

internal static void setThenTrim(ж<sliceHeader> h, sliceHeader o) {
    global::go.golib.HeaderStore.Store(h, o);
    h.Len--;
}

internal static void setLen(ж<sliceHeader> h, nint n) { h.Len = n; }

internal static void setNumLen(ж<reflect.SliceHeader> h, nint n) { h.Len = n; }

internal static void forward(ж<sliceHeader> h, sliceHeader o) { setWhole(h, o); }

internal static void setPointed(ref ж<sliceHeader> h, sliceHeader o) { global::go.golib.HeaderStore.Store(h, o); }

internal static void swap(ж<sliceHeader> a, ж<sliceHeader> b) {
    var aᴛ1 = a;
    var bᴛ1 = b;
    (var aᴛ2, var bᴛ2) = (b.Value, a.Value);
    global::go.golib.HeaderStore.Store(aᴛ1, aᴛ2);
    global::go.golib.HeaderStore.Store(bᴛ1, bᴛ2);
}

internal static void setInLiterals(ж<sliceHeader> h, sliceHeader o) {
    var oʗ1 = o;
    func([GoFunc("setInLiterals.func1")] () => {
        global::go.golib.HeaderStore.Store(h, oʗ1);
    })();
    func([GoFunc("setInLiterals.func2")] () => {
        h.Len = 1;
    })();
}

internal static nint setRepointed(ж<sliceHeader> hʗp, ж<sliceHeader> other, sliceHeader o) {
    ref var h = ref heap(hʗp, out var Ꮡh);

    func([GoFunc("setRepointed.func1")] () => {
        Ꮡh.ValueSlot.Len = 1;
    })();
    h = other;
    var oʗ1 = o;
    func([GoFunc("setRepointed.func2")] () => {
        global::go.golib.HeaderStore.Store(Ꮡh.ValueSlot, oʗ1);
    })();
    func([GoFunc("setRepointed.func3")] () => {
        Ꮡh.ValueSlot = other;
    })();
    h.Len--;
    return (~h).Len;
}

internal static void setDeferred(ж<sliceHeader> h, sliceHeader o) { GoFrame ᒐ = default; try {
    var oʗ1 = o;
    defer([GoFunc("setDeferred.func1")] () => {
        global::go.golib.HeaderStore.Store(h, oʗ1);
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint readLen(ref sliceHeader h) { return h.Len; }

internal static void setThrough(ref ж<sliceHeader> h, nint n) { h.Len = n; }

internal static void setDefined(headerPointer h, nint n) { ((ж<sliceHeader>)h).Len = n; }

internal static void setDefinedWhole(headerPointer h, sliceHeader o) { global::go.golib.HeaderStore.Store(((ж<sliceHeader>)h), o); }

internal static void setEmbedded(embedded e, nint n) { e.sliceHeader.Len = n; }

internal static void trimEmbedded(this ref embedded e, nint n) { e.sliceHeader.Len = n; }

internal static void copyNum(ж<reflect.SliceHeader> dst, ж<reflect.SliceHeader> Ꮡsrc) {
    ref var src = ref Ꮡsrc.DerefOrNull();

    global::go.golib.HeaderStore.Store(dst, src);
}

internal static void set(this ж<sliceHeader> h, sliceHeader o) { global::go.golib.HeaderStore.Store(h, o); }

internal static void trim(this ж<sliceHeader> h, nint n) { h.Len = n; }

internal static void set(this ж<stringHeader> h, stringHeader o) { global::go.golib.HeaderStore.Store(h, o); }

internal partial struct wholeStores_type /*dyn*/ {
    public @unsafe.Pointer Data;
    public nint Len;
    public nint Cap;
}

internal static void wholeStores(slice<byte> dataʗp) {
    ref var data = ref heap(dataʗp, out var Ꮡdata);

    ref var from = ref heap<sliceHeader>(header(Ꮡdata).Value, out var Ꮡfrom);

    @try("whole, cast", [GoFunc("wholeStores.func1")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        global::go.golib.HeaderStore.Copy(Ꮡb.Reinterpret<slice<byte>, sliceHeader>(), Ꮡdata.Reinterpret<slice<byte>, sliceHeader>());
        return (@string)b;
    });
    @try("whole, literal", [GoFunc("wholeStores.func2")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        global::go.golib.HeaderStore.Store(Ꮡb.Reinterpret<slice<byte>, sliceHeader>(), new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡdata.ValueSlot, 0)), 2, 2));
        return (@string)b;
    });
    var fromʗ1 = from;
    @try("whole, variable", [GoFunc("wholeStores.func3")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = header(Ꮡb);
        global::go.golib.HeaderStore.Store(h, fromʗ1);
        return (@string)b;
    });
    @try("whole, reflect.SliceHeader", [GoFunc("wholeStores.func4")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        global::go.golib.HeaderStore.Copy(Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>(), Ꮡdata.Reinterpret<slice<byte>, reflect.SliceHeader>());
        runtime.GC();
        return (@string)b;
    });
    @try("whole, reflect.StringHeader", [GoFunc("wholeStores.func5")] () => {
        ref var s = ref heap<@string>(out var Ꮡs);
        s = "";
        ref var t = ref heap<@string>(out var Ꮡt);
        t = "yo";
        global::go.golib.HeaderStore.Copy(Ꮡs.Reinterpret<@string, reflect.StringHeader>(), Ꮡt.Reinterpret<@string, reflect.StringHeader>());
        runtime.GC();
        return s;
    });
    @try("whole, string", [GoFunc("wholeStores.func6")] () => {
        ref var s = ref heap(new @string(), out var Ꮡs);
        global::go.golib.HeaderStore.Store(Ꮡs.Reinterpret<@string, stringHeader>(), new stringHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡdata.ValueSlot, 0)), 2));
        return s;
    });
    @try("whole, ints", [GoFunc("wholeStores.func7")] () => {
        ref var b = ref heap<slice<nint>>(out var Ꮡb);
        ref var e = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡe);
        unsafeSet(@unsafe.Pointer.FromPinnedBox(Ꮡb), @unsafe.Pointer.FromPinnedBox(Ꮡe));
        return b;
    });
    @try("whole, field address", [GoFunc("wholeStores.func8")] () => {
        ref var v = ref heap(new second(), out var Ꮡv);
        unsafeSet(@unsafe.Pointer.FromPinnedBox(Ꮡv.ᏑB), @unsafe.Pointer.FromPinnedBox(Ꮡdata));
        return (@string)v.B;
    });
    @try("whole, first field", [GoFunc("wholeStores.func9")] () => {
        var v = Ꮡ(new first());
        unsafeSet(dataWord(v.OrTypedNil()), @unsafe.Pointer.FromPinnedBox(Ꮡdata));
        return (@string)v.B;
    });
    @try("whole, data word", [GoFunc("wholeStores.func10")] () => {
        var v = Ꮡ(new second());
        unsafeSet(add(dataWord(v.OrTypedNil()), 8), @unsafe.Pointer.FromPinnedBox(Ꮡdata));
        return (@string)v.B;
    });
    @try("whole, reflect.New", [GoFunc("wholeStores.func11")] () => {
        var p = reflect.New(reflect.TypeOf(new second()));
        unsafeSet(add(p.UnsafePointer(), 8), @unsafe.Pointer.FromPinnedBox(Ꮡdata));
        return (@string)p.Elem().Interface()._<second>().B;
    });
    var fromʗ2 = from;
    @try("whole, parameter", [GoFunc("wholeStores.func12")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setWhole(header(Ꮡb), fromʗ2);
        return (@string)b;
    });
    var fromʗ3 = from;
    @try("whole, parameter then field", [GoFunc("wholeStores.func13")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setThenTrim(header(Ꮡb), fromʗ3);
        return (@string)b;
    });
    var fromʗ4 = from;
    @try("whole, forwarded", [GoFunc("wholeStores.func14")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = header(Ꮡb);
        forward(h, fromʗ4);
        return (@string)b;
    });
    var fromʗ5 = from;
    @try("whole, pointer to pointer", [GoFunc("wholeStores.func15")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        ref var h = ref heap<ж<sliceHeader>>(header(Ꮡb), out var Ꮡh);
        setPointed(ref (Ꮡh).DerefOrNull(), fromʗ5);
        return (@string)b;
    });
    var fromʗ6 = from;
    @try("whole, receiver", [GoFunc("wholeStores.func16")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        header(Ꮡb).set(fromʗ6);
        return (@string)Ꮡb.ValueSlot;
    });
    @try("whole, string receiver", [GoFunc("wholeStores.func17")] () => {
        ref var s = ref heap<@string>("abc", out var Ꮡs);
        (Ꮡs.Reinterpret<@string, stringHeader>()).set(new stringHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡdata.ValueSlot, 0)), 2));
        return Ꮡs.Value;
    });
    var fromʗ7 = from;
    @try("whole, struct field", [GoFunc("wholeStores.func18")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var v = new holder(header(Ꮡb));
        global::go.golib.HeaderStore.Store(v.h, fromʗ7);
        return (@string)b;
    });
    var fromʗ8 = from;
    @try("whole, captured", [GoFunc("wholeStores.func19")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = header(Ꮡb);
        var fromʗ9 = fromʗ8;
        var hʗ1 = h;
        func([GoFunc("wholeStores.func19.1")] () => {
            global::go.golib.HeaderStore.Store(hʗ1, fromʗ9);
        })();
        return (@string)b;
    });
    var fromʗ10 = from;
    @try("whole, captured parameter", [GoFunc("wholeStores.func20")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setInLiterals(header(Ꮡb), fromʗ10);
        return (@string)b;
    });
    var fromʗ11 = from;
    @try("whole, in literals, repointed", [GoFunc("wholeStores.func21")] () => {
        ref var a = ref heap<slice<byte>>(out var Ꮡa);
        a = Ꮡdata.ValueSlot[..3];
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        b = Ꮡdata.ValueSlot[..2];
        nint n = setRepointed(header(Ꮡa), header(Ꮡb), fromʗ11);
        return fmt.Sprint((@string)a, (@string)b, n);
    });
    var fromʗ12 = from;
    @try("whole, deferred", [GoFunc("wholeStores.func22")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setDeferred(header(Ꮡb), fromʗ12);
        return (@string)b;
    });
    @try("whole, swap", [GoFunc("wholeStores.func23")] () => {
        ref var a = ref heap<slice<byte>>(out var Ꮡa);
        a = slice<byte>("abc"u8);
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        b = slice<byte>("de"u8);
        swap(header(Ꮡa), header(Ꮡb));
        return ((sstring)a) + ((sstring)b);
    });
    var fromʗ13 = from;
    @try("whole, pair", [GoFunc("wholeStores.func24")] () => {
        ref var a = ref heap<slice<byte>>(out var Ꮡa);
        a = slice<byte>("abc"u8);
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        b = slice<byte>("de"u8);
        var valᴛ1 = header(Ꮡa);
        var valᴛ3 = header(Ꮡb);
        (var valᴛ2, var valᴛ4) = (fromʗ13, new sliceHeader());
        global::go.golib.HeaderStore.Store(valᴛ1, valᴛ2);
        global::go.golib.HeaderStore.Store(valᴛ3, valᴛ4);
        return fmt.Sprint((@string)a, b == nil);
    });
    var fromʗ14 = from;
    @try("whole, comma ok", [GoFunc("wholeStores.func25")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        bool ok = default;
        var m = new map<nint, sliceHeader>{[1] = fromʗ14};
        var valᴛ5 = header(Ꮡb);
        (var valᴛ6, ok) = m[1, ꟷ];
        global::go.golib.HeaderStore.Store(valᴛ5, valᴛ6);
        return fmt.Sprint((@string)b, ok);
    });
    var fromʗ15 = from;
    @try("whole, for post", [GoFunc("wholeStores.func26")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        for ((var h, nint i) = (header(Ꮡb), 0); i < 1; global::go.golib.HeaderStore.Store(h, fromʗ15)) {
            i++;
        }
        return (@string)b;
    });
    @try("whole, zero", [GoFunc("wholeStores.func27")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        global::go.golib.HeaderStore.Store(header(Ꮡb), new sliceHeader());
        return b == nil;
    });
    @try("whole, shared", [GoFunc("wholeStores.func28")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        ref var c = ref heap<slice<byte>>(slice<byte>("xyz"u8), out var Ꮡc);
        global::go.golib.HeaderStore.Copy(header(Ꮡb), header(Ꮡc));
        b[0] = (byte)'X';
        return (@string)c;
    });
    var fromʗ16 = from;
    @try("whole, defined pointer", [GoFunc("wholeStores.func29")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = new headerPointer(header(Ꮡb));
        global::go.golib.HeaderStore.Store(((ж<sliceHeader>)h), fromʗ16);
        return (@string)b;
    });
    var fromʗ17 = from;
    @try("whole, defined parameter", [GoFunc("wholeStores.func30")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setDefinedWhole(header(Ꮡb), fromʗ17);
        return (@string)b;
    });
    var fromʗ18 = from;
    @try("whole, defined pair", [GoFunc("wholeStores.func31")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        nint n = 0;
        var h = new headerPointer(header(Ꮡb));
        var hᴛ1 = ((ж<sliceHeader>)h);
        (var hᴛ2, n) = (fromʗ18, 1);
        global::go.golib.HeaderStore.Store(hᴛ1, hᴛ2);
        return fmt.Sprint((@string)b, n);
    });
    var fromʗ19 = from;
    @try("whole, embedded pointer", [GoFunc("wholeStores.func32")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var e = new embedded(header(Ꮡb));
        global::go.golib.HeaderStore.Store(e.sliceHeader, fromʗ19);
        return (@string)b;
    });
    @try("whole, unnamed literal", [GoFunc("wholeStores.func33")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        global::go.golib.HeaderStore.Store<sliceHeader>(header(Ꮡb), new wholeStores_type(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡdata.ValueSlot, 0)), 2, 2));
        return (@string)b;
    });
    var fromʗ20 = from;
    @try("whole, unnamed pair", [GoFunc("wholeStores.func34")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        ref var c = ref heap<slice<byte>>(out var Ꮡc);
        var valᴛ7 = header(Ꮡb);
        var valᴛ9 = header(Ꮡc);
        (var valᴛ8, var valᴛ10) = (new wholeStores_type(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡdata.ValueSlot, 0)), 2, 2), fromʗ20);
        global::go.golib.HeaderStore.Store<sliceHeader>(valᴛ7, valᴛ8);
        global::go.golib.HeaderStore.Store(valᴛ9, valᴛ10);
        return ((sstring)b) + ((sstring)c);
    });
    var fromʗ21 = from;
    @try("whole, through an unnamed struct", [GoFunc("wholeStores.func35")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        global::go.golib.HeaderStore.Store<wholeStores_type>(Ꮡb.Reinterpret<slice<byte>, wholeStores_type>(), fromʗ21);
        return (@string)b;
    });
    @try("whole, number parameters", [GoFunc("wholeStores.func36")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        copyNum(Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>(), Ꮡdata.Reinterpret<slice<byte>, reflect.SliceHeader>());
        return (@string)b;
    });
    var fromʗ22 = from;
    @try("whole, no view", [GoFunc("wholeStores.func37")] () => {
        var (h, g) = (@new<sliceHeader>(), @new<sliceHeader>());
        global::go.golib.HeaderStore.Store(h, fromʗ22);
        global::go.golib.HeaderStore.Copy(g, h);
        return (~g).Len;
    });
}

internal partial struct fieldStores_x /*dyn*/ {
    internal @string s;
    internal slice<byte> b;
}

internal partial struct fieldStores_type /*dyn*/ {
    internal @unsafe.Pointer p;
    internal nint n, c;
}

internal partial struct fieldStores_info /*dyn*/ {
    public uint32 Next, Action, Length;
    public uint16 Name;
}

internal static void fieldStores(slice<byte> dataʗp) {
    ref var data = ref heap(dataʗp, out var Ꮡdata);

    ref var from = ref heap<sliceHeader>(header(Ꮡdata).Value, out var Ꮡfrom);

    @try("field, variable", [GoFunc("fieldStores.func1")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        h.Len = 2;
        return (@string)b;
    });
    @try("field, cast", [GoFunc("fieldStores.func2")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        Ꮡb.Reinterpret<slice<byte>, sliceHeader>().Len = 2;
        return (@string)b;
    });
    @try("field, dereferenced", [GoFunc("fieldStores.func3")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        h.Len = 2;
        return (@string)b;
    });
    @try("field, parameter", [GoFunc("fieldStores.func4")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        setLen(h, 2);
        return (@string)b;
    });
    @try("field, receiver", [GoFunc("fieldStores.func5")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        h.trim(2);
        return (@string)b;
    });
    @try("field, struct field", [GoFunc("fieldStores.func6")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var v = Ꮡ(new holder(header(Ꮡb)));
        v.h.Len -= 1;
        return (@string)b;
    });
    @try("field, read", [GoFunc("fieldStores.func7")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        return readLen(ref (h).DerefOrNull());
    });
    var fromʗ1 = from;
    @try("field, tuple", [GoFunc("fieldStores.func8")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = header(Ꮡb);
        (h.Data, h.Len, h.Cap) = (fromʗ1.Data, 2, 2);
        return (@string)b;
    });
    @try("field, reflect.SliceHeader", [GoFunc("fieldStores.func9")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
        h.Len = 2;
        return (@string)b;
    });
    @try("field, reflect cast", [GoFunc("fieldStores.func10")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>().Len--;
        return (@string)b;
    });
    @try("field, inline slice words", [GoFunc("fieldStores.func11")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([1, 2, 3]), out var Ꮡs);
        var t = slice<nint>([7, 8, 9]);
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(t, 0));
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Len = 2;
        return fmt.Sprint(s, cap(s));
    });
    @try("field, inline string words", [GoFunc("fieldStores.func12")] () => {
        ref var s = ref heap<@string>(out var Ꮡs);
        s = "hello";
        ref var t = ref heap<@string>(out var Ꮡt);
        t = "world";
        Ꮡs.Reinterpret<@string, stringHeader>().Data = (Ꮡt.Reinterpret<@string, stringHeader>()).Value.Data;
        Ꮡs.Reinterpret<@string, stringHeader>().Len = 2;
        return s;
    });
    @try("field, reflect.StringHeader", [GoFunc("fieldStores.func13")] () => {
        ref var s = ref heap<@string>("hello", out var Ꮡs);
        var h = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
        h.Len = 3;
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Len--;
        return s;
    });
    @try("field, bytes to string inline", [GoFunc("fieldStores.func14")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ref var s = ref heap(new @string(), out var Ꮡs);
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Data = (Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>()).Data;
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Len = len(b);
        return s;
    });
    @try("field, inline cap then len", [GoFunc("fieldStores.func15")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([1, 2, 3]), out var Ꮡs);
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Cap = 2;
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Len = 2;
        return fmt.Sprint(s, cap(s));
    });
    @try("field, inline into a nil slice", [GoFunc("fieldStores.func16")] () => {
        var t = slice<nint>([7, 8, 9]);
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1));
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Len = 1;
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Cap = 2;
        s[0] = 80;
        return fmt.Sprint(s, cap(s), t);
    });
    @try("field, string to bytes inline", [GoFunc("fieldStores.func17")] () => {
        ref var s = ref heap<@string>("abcdef"u8[1..4], out var Ꮡs);
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>().Data = (Ꮡs.Reinterpret<@string, reflect.StringHeader>()).Data;
        Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>().Cap = len(s);
        Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>().Len = len(s);
        return fmt.Sprint((@string)b, cap(b));
    });
    @try("field, two views of one variable", [GoFunc("fieldStores.func18")] () => {
        var t = slice<nint>([7, 8, 9]);
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        var (h, g) = (Ꮡs.Reinterpret<slice<nint>, sliceHeader>(), Ꮡs.Reinterpret<slice<nint>, sliceHeader>());
        h.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(t, 0));
        g.Len = 1;
        h.Cap = 3;
        return fmt.Sprint(s, cap(s), h.Len, g.Cap);
    });
    @try("field, inline, two variables in turn", [GoFunc("fieldStores.func19")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        b = slice<byte>("abc"u8);
        ref var c = ref heap<slice<byte>>(out var Ꮡc);
        c = slice<byte>("defg"u8);
        ref var s = ref heap(new @string(), out var Ꮡs);
        ref var t = ref heap(new @string(), out var Ꮡt);
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Data = (Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>()).Data;
        Ꮡt.Reinterpret<@string, reflect.StringHeader>().Data = (Ꮡc.Reinterpret<slice<byte>, reflect.SliceHeader>()).Data;
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Len = len(b);
        Ꮡt.Reinterpret<@string, reflect.StringHeader>().Len = len(c);
        return s + " " + t;
    });
    @try("field, inline through a struct's fields", [GoFunc("fieldStores.func20")] () => {
        ref var x = ref heap(new fieldStores_x(), out var Ꮡx);
        ref var c = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡc);
        Ꮡx.of(fieldStores_x.Ꮡs).Reinterpret<@string, stringHeader>().Data = (Ꮡc.Reinterpret<slice<byte>, sliceHeader>()).Value.Data;
        Ꮡx.of(fieldStores_x.Ꮡs).Reinterpret<@string, stringHeader>().Len = 2;
        Ꮡx.of(fieldStores_x.Ꮡb).Reinterpret<slice<byte>, sliceHeader>().Data = (Ꮡc.Reinterpret<slice<byte>, sliceHeader>()).Value.Data;
        Ꮡx.of(fieldStores_x.Ꮡb).Reinterpret<slice<byte>, sliceHeader>().Cap = 3;
        Ꮡx.of(fieldStores_x.Ꮡb).Reinterpret<slice<byte>, sliceHeader>().Len = 3;
        return x.s + " " + ((@string)x.b);
    });
    @try("field, inline, collected between", [GoFunc("fieldStores.func21")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ref var s = ref heap(new @string(), out var Ꮡs);
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Data = (Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>()).Data;
        runtime.GC();
        runtime.Gosched();
        Ꮡs.Reinterpret<@string, reflect.StringHeader>().Len = len(b);
        return s;
    });
    @try("field, assigned between", [GoFunc("fieldStores.func22")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([1, 2, 3]), out var Ꮡs);
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Cap = 2;
        s = [4, 5, 6, 7];
        Ꮡs.Reinterpret<slice<nint>, sliceHeader>().Len = 3;
        return fmt.Sprint(s, cap(s));
    });
    @try("field, reflect parameter", [GoFunc("fieldStores.func23")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        setNumLen(Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>(), 2);
        return (@string)b;
    });
    @try("field, own number header", [GoFunc("fieldStores.func24")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = Ꮡb.Reinterpret<slice<byte>, numHeader>();
        h.Len = 2;
        h.Cap = 2;
        return fmt.Sprint((@string)b, cap(b));
    });
    @try("field, bytes to string", [GoFunc("fieldStores.func25")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ref var s = ref heap(new @string(), out var Ꮡs);
        var bh = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
        var sh = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
        sh.Data = bh.Data;
        sh.Len = bh.Len;
        return s;
    });
    @try("field, string to bytes", [GoFunc("fieldStores.func26")] () => {
        ref var s = ref heap<@string>(fmt.Sprint("abc", len(Ꮡdata.ValueSlot)), out var Ꮡs);
        return (@string)stringBytes(Ꮡs);
    });
    @try("field, literal to bytes", [GoFunc("fieldStores.func27")] () => {
        ref var s = ref heap<@string>("abc", out var Ꮡs);
        return (@string)stringBytes(Ꮡs);
    });
    @try("field, package string to bytes", [GoFunc("fieldStores.func28")] () => (@string)stringBytes(Ꮡgreeting));
    @try("field, pointer to pointer", [GoFunc("fieldStores.func29")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ref var h = ref heap<ж<sliceHeader>>(header(Ꮡb), out var Ꮡh);
        setThrough(ref (Ꮡh).DerefOrNull(), 2);
        return (@string)b;
    });
    @try("field, local pointer to pointer", [GoFunc("fieldStores.func30")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ref var h = ref heap<ж<sliceHeader>>(header(Ꮡb), out var Ꮡh);
        var p = Ꮡh;
        p.ValueSlot.Len = 2;
        p.ValueSlot.Len--;
        return (@string)b;
    });
    @try("field, defined pointer", [GoFunc("fieldStores.func31")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = new headerPointer(header(Ꮡb));
        ((ж<sliceHeader>)h).Len--;
        ((ж<sliceHeader>)h).Cap = 2;
        return fmt.Sprint((@string)b, cap(b));
    });
    @try("field, defined cast", [GoFunc("fieldStores.func32")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        ((ж<sliceHeader>)((headerPointer)@unsafe.Pointer.To<sliceHeader>(@unsafe.Pointer.FromPinnedBox(Ꮡb)))).Len = 2;
        return (@string)b;
    });
    @try("field, defined parameter", [GoFunc("fieldStores.func33")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        setDefined(header(Ꮡb), 2);
        return (@string)b;
    });
    @try("field, defined no view", [GoFunc("fieldStores.func34")] () => {
        var h = new numPointer(Ꮡ(new numHeader()));
        ((ж<numHeader>)h).Len = 2;
        ((ж<numHeader>)h).Len++;
        return h.Value;
    });
    @try("field, embedded pointer", [GoFunc("fieldStores.func35")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var e = new embedded(header(Ꮡb));
        e.sliceHeader.Len = 2;
        return (@string)b;
    });
    @try("field, pointer to embedded", [GoFunc("fieldStores.func36")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var e = Ꮡ(new embedded(header(Ꮡb)));
        e.Value.sliceHeader.Len--;
        return (@string)b;
    });
    @try("field, embedded twice", [GoFunc("fieldStores.func37")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var e = new nested(new embedded(header(Ꮡb)));
        (e.embedded.sliceHeader.Len, e.embedded.sliceHeader.Cap) = (1, 2);
        return (@string)b;
    });
    @try("field, embedded parameter", [GoFunc("fieldStores.func38")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        setEmbedded(new embedded(header(Ꮡb)), 2);
        return (@string)b;
    });
    @try("field, embedded receiver", [GoFunc("fieldStores.func39")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var e = new embedded(header(Ꮡb));
        e.trimEmbedded(2);
        return (@string)b;
    });
    @try("field, unnamed struct", [GoFunc("fieldStores.func40")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        Ꮡb.Reinterpret<slice<byte>, fieldStores_type>().n = 2;
        return (@string)b;
    });
    @try("field, data stored last", [GoFunc("fieldStores.func41")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var (sh, bh) = (Ꮡgreeting.Reinterpret<@string, reflect.StringHeader>(), Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>());
        bh.Len = sh.Len;
        runtime.GC();
        bh.Data = sh.Data;
        runtime.GC();
        bh.Cap = len(greeting);
        return (@string)b;
    });
    @try("field of a viewed struct", [GoFunc("fieldStores.func42")] () => {
        ref var r = ref heap<Δrecord>(new Δrecord(7, slice<byte>("hello"u8), 9), out var Ꮡr);
        Ꮡr.Reinterpret<Δrecord, recordView>().Ꮡh.Len = 4;
        var v = Ꮡr.Reinterpret<Δrecord, recordView>();
        v.Ꮡh.Len--;
        v.Ꮡh.Cap = 3;
        v.id++;
        v.n--;
        return fmt.Sprint(r.id, (@string)r.b, cap(r.b), r.n, v.h.Len);
    });
    @try("field of a viewed struct, whole", [GoFunc("fieldStores.func43")] () => {
        ref var r = ref heap<Δrecord>(new Δrecord(7, slice<byte>("hello"u8), 9), out var Ꮡr);
        var v = Ꮡr.Reinterpret<Δrecord, recordView>();
        global::go.golib.HeaderStore.Store(v.Ꮡh, new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(r.b, 1)), 3, 4));
        runtime.GC();
        return fmt.Sprint(r.id, (@string)r.b, cap(r.b), r.n);
    });
    @try("field of a viewed struct, append", [GoFunc("fieldStores.func44")] () => {
        ref var r = ref heap(new Δrecord(), out var Ꮡr);
        var v = Ꮡr.Reinterpret<Δrecord, recordView>();
        foreach (var i in range(3)) {
            ref var next = ref heap<slice<byte>>(new slice<byte>(i + 1), out var Ꮡnext);
            copy(next, r.b);
            next[i] = (byte)('a' + i);
            global::go.golib.HeaderStore.Copy(v.Ꮡh, header(Ꮡnext));
        }
        return (@string)r.b;
    });
    @try("field, uint16s in bytes", [GoFunc("fieldStores.func45")] () => {
        var buffer = slice<byte>([0xff, 0xff, (byte)'a', (byte)'a', (byte)'.', (byte)'.', (byte)'t', (byte)'t']);
        ref var name = ref heap<slice<uint16>>(out var Ꮡname);
        var sh = Ꮡname.Reinterpret<slice<uint16>, reflect.SliceHeader>();
        sh.Data = (uintptr)Ꮡ(buffer, 2);
        sh.Len = 3;
        sh.Cap = 3;
        runtime.GC();
        @string before = fmt.Sprintf("%x"u8, name);
        name[0] = 0x6262;
        (buffer[4], buffer[5]) = ((byte)'-', (byte)'-');
        runtime.KeepAlive(buffer);
        return fmt.Sprintf("%s %x %s %d %d"u8, before, name, buffer[2..], len(name), cap(name));
    });
    @try("field, a struct over the buffer", [GoFunc("fieldStores.func46")] () => {
        array<byte> Δarray = new(32);
        @string texts = "";
        foreach (var (_, buffer) in range(slice<slice<byte>>([new slice<byte>(32), Δarray[..]]))) {
            copy(buffer[20..], "aabbcc"u8);
            var raw = Ꮡ(buffer, 8).Reinterpret<byte, fieldStores_info>();
            ref var name = ref heap<slice<uint16>>(out var Ꮡname);
            var sh = Ꮡname.Reinterpret<slice<uint16>, reflect.SliceHeader>();
            sh.Data = (uintptr)raw.ᏑName;
            (sh.Len, sh.Cap) = (3, 3);
            runtime.GC();
            texts += fmt.Sprintf("%x "u8, name);
            (name[1], raw.Name) = (0x2d2d, 0x2e2e);
            texts += fmt.Sprintf("%s "u8, buffer[20..26]);
        }
        return texts;
    });
    @try("field, int32s as bytes", [GoFunc("fieldStores.func47")] () => {
        ref var numbers = ref heap<slice<int32>>(slice<int32>([0x01010101, 0x02020202, 0x03030303]), out var Ꮡnumbers);
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var (fromΔ1, to) = (Ꮡnumbers.Reinterpret<slice<int32>, reflect.SliceHeader>(), Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>());
        (to.Data, to.Len, to.Cap) = (fromΔ1.Data, fromΔ1.Len * 4, fromΔ1.Cap * 4);
        (b[4], b[5], b[6], b[7]) = (9, 9, 9, 9);
        numbers[2] = 0;
        to.Len--;
        return fmt.Sprintf("%x %x %d %d"u8, numbers, b, len(b), cap(b));
    });
    @try("field, bytes in the middle of int32s", [GoFunc("fieldStores.func48")] () => {
        var numbers = slice<int32>([0x01010101, 0x02020202, 0x03030303]);
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        var h = header(Ꮡb);
        h.Data = @unsafe.Pointer.FromPinnedBox(Ꮡ(numbers, 1));
        (h.Len, h.Cap) = (4, 8);
        b = append(b, (byte)7, (byte)7, (byte)7, (byte)7);
        return fmt.Sprintf("%x %x"u8, numbers, b);
    });
    @try("field, no view", [GoFunc("fieldStores.func49")] () => {
        var h = Ꮡ(new numHeader());
        var p = h.ᏑLen;
        p.Value = 4;
        h.Cap++;
        return h.Value;
    });
}

partial struct names /*[]@string*/;

partial struct embedView {
    internal nint id;
    /*embed*/ internal sliceHeader sliceHeader;
    internal nint n;
}

internal static void setInt(ref nint p, nint n) { p = n; }

internal static void setCore<P>(P p, nint n)
    where P : /* ~*go2cs/HeaderStoreCommits.sliceHeader */ ICorePointer<P, sliceHeader>
{ (p?.Box).Len = n; }

internal static void setCoreWhole<P>(P p, sliceHeader o)
    where P : /* ~*go2cs/HeaderStoreCommits.sliceHeader */ ICorePointer<P, sliceHeader>
{ global::go.golib.HeaderStore.Store((p?.Box), o); }

internal static void setConverted<P>(P p, nint n)
    where P : /* ~*go2cs/HeaderStoreCommits.sliceHeader */ ICorePointer<P, sliceHeader>
{ (p?.Box).Len = n; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object noPanicˢ = (@string)"no panic"u8;

internal static void wordStores(slice<byte> dataʗp) {
    ref var data = ref heap(dataʗp, out var Ꮡdata);

    @try("word, length", [GoFunc("wordStores.func1")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var p = header(Ꮡb).of(sliceHeader.ᏑLen);
        p.Value = 2;
        return (@string)b;
    });
    @try("word, capacity", [GoFunc("wordStores.func2")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8)[..2], out var Ꮡb);
        var h = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
        var p = h.ᏑCap;
        p.Value--;
        return fmt.Sprint((@string)b, cap(b), h.Len, h.Cap);
    });
    @try("word, argument", [GoFunc("wordStores.func3")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        setInt(ref (h.of(sliceHeader.ᏑLen)).DerefOrNull(), 1);
        return fmt.Sprint((@string)b, (~h).Len);
    });
    @try("word, the slice changes", [GoFunc("wordStores.func4")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var evalᴛ1 = header(Ꮡb);
        var evalᴛ2 = header(Ꮡb);
        var (p, q) = (evalᴛ1.of(sliceHeader.ᏑLen), evalᴛ2.of(sliceHeader.ᏑCap));
        b = new slice<byte>(5, 9);
        nint n = p.Value;
        nint c = q.Value;
        p.Value += 2;
        b = append(b, (byte)1, (byte)2);
        return fmt.Sprint(n, c, len(b), p.Value, q.Value == cap(b));
    });
    @try("word, computed", [GoFunc("wordStores.func5")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡb), 8))).Value = 2;
        (@unsafe.Pointer.To<nint>(add(@unsafe.Pointer.FromPinnedBox(Ꮡb), /* unsafe.Offsetof(sliceHeader{}.Cap) */ (uintptr)16))).Value = 2;
        return fmt.Sprint((@string)b, cap(b));
    });
    @try("word, computed from the header", [GoFunc("wordStores.func6")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = header(Ꮡb);
        var p = @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), /* unsafe.Offsetof(h.Len) */ (uintptr)8));
        p.Value = 1;
        return fmt.Sprint((@string)b, p == h.of(sliceHeader.ᏑLen), p == h.of(sliceHeader.ᏑCap));
    });
    @try("word, unsigned", [GoFunc("wordStores.func7")] () => {
        ref var s = ref heap<names>(new names(new @string[]{"a", "b", "c"}.slice()), out var Ꮡs);
        var n = @unsafe.Pointer.To<uintptr>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs), 8));
        n.Value--;
        return fmt.Sprint(s, n.Value);
    });
    @try("word, struct field and element", [GoFunc("wordStores.func8")] () => {
        ref var v = ref heap<second>(new second(1, slice<byte>("abc"u8)), out var Ꮡv);
        var s = slice<slice<@string>>([["a", "b"], ["c", "d"]]);
        (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡv), 16))).Value = 2;
        (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), 8))).Value = 1;
        return fmt.Sprint((@string)v.B, s);
    });
    @try("word, collected between", [GoFunc("wordStores.func9")] () => {
        var (p, q) = func([GoFunc("wordStores.func9.1")] (ж<nint>, ж<slice<byte>>) () => {
            ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
            return (header(Ꮡb).of(sliceHeader.ᏑLen), Ꮡb);
        })();
        runtime.GC();
        p.Value = 2;
        return (@string)(q.ValueSlot);
    });
    @try("reflection, field", [GoFunc("wordStores.func10")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        var h = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
        reflect.ValueOf(h.OrTypedNil()).Elem().Field(1).SetInt(2);
        reflect.ValueOf(h.OrTypedNil()).Elem().FieldByName("Cap").SetInt(2);
        return fmt.Sprint((@string)b, cap(b));
    });
    @try("reflection, whole", [GoFunc("wordStores.func11")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        reflect.ValueOf(header(Ꮡb).OrTypedNil()).Elem().Set(reflect.ValueOf(header(Ꮡdata).Value));
        return (@string)Ꮡb.ValueSlot;
    });
    @try("reflection, string", [GoFunc("wordStores.func12")] () => {
        ref var s = ref heap<@string>("hello", out var Ꮡs);
        reflect.ValueOf(Ꮡs.Reinterpret<@string, reflect.StringHeader>().OrTypedNil()).Elem().Field(1).SetInt(4);
        return Ꮡs.Value;
    });
    @try("type parameter, field", [GoFunc("wordStores.func13")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        setCore(header(Ꮡb), 2);
        return (@string)b;
    });
    @try("type parameter, whole", [GoFunc("wordStores.func14")] () => {
        ref var b = ref heap<slice<byte>>(out var Ꮡb);
        setCoreWhole(new headerPointer(header(Ꮡb)), header(Ꮡdata).Value);
        return (@string)b;
    });
    @try("type parameter, converted", [GoFunc("wordStores.func15")] () => {
        ref var b = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡb);
        setConverted(header(Ꮡb), 2);
        return (@string)b;
    });
    @try("type parameter, nil", [GoFunc("wordStores.func16")] () => {
        setCore((ж<sliceHeader>)nil, 2);
        return noPanicˢ;
    });
    @try("type parameter, nil converted", [GoFunc("wordStores.func17")] () => {
        setConverted((ж<sliceHeader>)nil, 2);
        return noPanicˢ;
    });
    @try("embedded in a viewed struct", [GoFunc("wordStores.func18")] () => {
        ref var r = ref heap<Δrecord>(new Δrecord(7, slice<byte>("hello"u8), 9), out var Ꮡr);
        Ꮡr.Reinterpret<Δrecord, embedView>().of(embedView.ᏑsliceHeader).Len = 4;
        var v = Ꮡr.Reinterpret<Δrecord, embedView>();
        v.of(embedView.ᏑsliceHeader).Len--;
        (v.of(embedView.ᏑsliceHeader).Cap, v.id) = (3, 8);
        v.n++;
        return fmt.Sprint(r.id, (@string)r.b, cap(r.b), r.n, v.sliceHeader.Len);
    });
    @try("embedded in a viewed struct, word", [GoFunc("wordStores.func19")] () => {
        ref var r = ref heap<Δrecord>(new Δrecord(7, slice<byte>("hello"u8), 9), out var Ꮡr);
        var (p, q) = (Ꮡr.Reinterpret<Δrecord, embedView>().of(embedView.ᏑLen), Ꮡr.Reinterpret<Δrecord, recordView>().Ꮡh.of(sliceHeader.ᏑCap));
        (p.Value, q.Value) = (2, 3);
        return fmt.Sprint((@string)r.b, cap(r.b));
    });
    @try("embedded, no view", [GoFunc("wordStores.func20")] () => {
        var v = Ꮡ(new embedView(n: 1));
        v.of(embedView.ᏑsliceHeader).Len = 4;
        var p = v.of(embedView.ᏑCap);
        p.Value = 5;
        return fmt.Sprint(v.Len, v.Cap, v.n);
    });
}

internal static void received(slice<byte> data) {
    var (lens, words) = (new channel<nint>(4), new channel<@unsafe.Pointer>(2));

    var dataʗ1 = data;
    var lensʗ1 = lens;
    @try("select: a slice's length", [GoFunc("received.func1")] () => {
        ref var b = ref heap<slice<byte>>(dataʗ1[..5], out var Ꮡb);
        var h = header(Ꮡb);
        lensʗ1.ᐸꟷ(2);
        var lensᴛ1 = lensʗ1;
        switch (select(ᐸꟷ(lensᴛ1, ꓸꓸꓸ))) {
        case 0 when lensᴛ1.ꟷᐳ(out var hᴛ1): {
            h.Len = hᴛ1;
            break;
        }}
        return (@string)b;
    });
    var dataʗ2 = data;
    var lensʗ2 = lens;
    @try("select: length, then capacity with ok", [GoFunc("received.func2")] () => {
        ref var b = ref heap<slice<byte>>(dataʗ2[..5], out var Ꮡb);
        var h = header(Ꮡb);
        var ok = false;
        lensʗ2.ᐸꟷ(3);
        lensʗ2.ᐸꟷ(4);
        var lensᴛ2 = lensʗ2;
        switch (builtin.trySelect(ᐸꟷ(lensᴛ2, ꓸꓸꓸ))) {
        case 0 when lensᴛ2.ꟷᐳ(out var hᴛ2): {
            h.Len = hᴛ2;
            break;
        }
        default: {
            break;
        }}
        var lensᴛ3 = lensʗ2;
        switch (builtin.trySelect(ᐸꟷ(lensᴛ3, ꓸꓸꓸ))) {
        case 0 when lensᴛ3.ꟷᐳ(out var hᴛ3, out ok): {
            h.Cap = hᴛ3;
            break;
        }
        default: {
            break;
        }}
        return fmt.Sprint((@string)b, cap(b), ok);
    });
    var lensʗ3 = lens;
    var wordsʗ1 = words;
    @try("select: a string's length", [GoFunc("received.func3")] () => {
        ref var s = ref heap<@string>("abcdef", out var Ꮡs);
        var h = Ꮡs.Reinterpret<@string, stringHeader>();
        lensʗ3.ᐸꟷ(3);
        var lensᴛ4 = lensʗ3;
        var wordsᴛ1 = wordsʗ1;
        switch (select(ᐸꟷ(lensᴛ4, ꓸꓸꓸ), ᐸꟷ(wordsᴛ1, ꓸꓸꓸ))) {
        case 0 when lensᴛ4.ꟷᐳ(out var hᴛ4): {
            h.Len = hᴛ4;
            break;
        }
        case 1 when wordsᴛ1.ꟷᐳ(out _): {
            break;
        }}
        return s;
    });
    var dataʗ3 = data;
    var wordsʗ2 = words;
    @try("select: a slice's data", [GoFunc("received.func4")] () => {
        ref var b = ref heap<slice<byte>>(dataʗ3.slice(0, 2, 2), out var Ꮡb);
        wordsʗ2.ᐸꟷ(@unsafe.Pointer.FromPinnedBox(Ꮡ(dataʗ3, 3)));
        var wordsᴛ2 = wordsʗ2;
        switch (select(ᐸꟷ(wordsᴛ2, ꓸꓸꓸ))) {
        case 0 when wordsᴛ2.ꟷᐳ(out var valueᴛ1): {
            header(Ꮡb).Data = valueᴛ1;
            break;
        }}
        return (@string)b;
    });
    var wordsʗ3 = words;
    @try("select: an interface's data", [GoFunc("received.func5")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        v = 1.5D;
        var e = Ꮡv.Reinterpret<any, eface>();
        wordsʗ3.ᐸꟷ(dataWord(2.5D));
        var wordsᴛ3 = wordsʗ3;
        switch (select(ᐸꟷ(wordsᴛ3, ꓸꓸꓸ))) {
        case 0 when wordsᴛ3.ꟷᐳ(out e.data): {
            global::go.golib.HeaderStore.Commit(e);
            break;
        }}
        return v;
    });
}

internal static void main() {
    var data = slice<byte>("hi there"u8);
    wholeStores(data);
    fieldStores(data);
    wordStores(data);
    received(data);
}

} // end main_package

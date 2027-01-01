namespace go;

using fmt = fmt_package;
using generic = HeaderStoresHandedOn.generic_package;
using @unsafe = unsafe_package;
using HeaderStoresHandedOn;
using System.Runtime.CompilerServices;
using ꓸꓸꓸжint32 = variadic<ж<int32>>;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object oldˢ = (@string)"old"u8;

internal static partial void clauses() {
    ref var a = ref heap<int32>(out var Ꮡa);
    a = (int32)3;
    ref var b = ref heap<int32>(out var Ꮡb);
    b = (int32)4;
    var vs = slice<ж<int32>>([Ꮡa, Ꮡb]);
    ref var x = ref heap<Enum>((Enum)1, out var Ꮡx);
    ref var m = ref heap(new msg(), out var Ꮡm);
    var vp = field(Ꮡm);

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func1")] void @try(@string name, Action f) {
        Ꮡm.Value.e = Ꮡx;
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("clauses.func1.1.1")] () => {
                var r = recover(); if (r != nil) {
                    fmt.Println(name, "panic", r);
                }
            }, ref ᒐ);
            f();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        if (Ꮡm.Value.e == nil) {
            fmt.Println(name, "nil", Ꮡx.Value);
            return;
        }
        fmt.Println(name, Ꮡm.Value.e.Value, Ꮡx.Value);
    }

    [GoFunc("clauses.func2")] channel<ж<int32>> filled(params ꓸꓸꓸжint32 valuesʗp) {
        var values = valuesʗp.sslice();
        var cΔ1 = new channel<ж<int32>>(len(values));
        foreach (var (_, value) in range(values)) {
            cΔ1.ᐸꟷ(value);
        }
        close(cΔ1);
        return cΔ1;
    }

    var vpʗ1 = vp;
    var vsʗ1 = vs;
    @try("range slice", [GoFunc("clauses.func3")] () => {
        foreach (var (_, vᴛ1) in range(vsʗ1)) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ1, vᴛ1);

            fmt.Println("in", Ꮡm.Value.e.Value);
        }
    });
    var vpʗ2 = vp;
    @try("range map", [GoFunc("clauses.func4")] () => {
        foreach (var (_, vᴛ2) in new map<@string, ж<int32>>{["k"] = Ꮡb}) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ2, vᴛ2);

        }
    });
    var vpʗ3 = vp;
    @try("range keys", [GoFunc("clauses.func5")] () => {
        foreach (var (kᴛ1, _) in new map<ж<int32>, bool>{[Ꮡa] = true}) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ3, kᴛ1);

        }
    });
    var filledʗ1 = filled;
    var vpʗ4 = vp;
    @try("range channel", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func6")] () => {
        foreach (var iᴛ1 in filledʗ1(Ꮡa, Ꮡb)) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ4, iᴛ1);
            fmt.Println("in", Ꮡm.Value.e.Value);
        }
    });
    var vpʗ5 = vp;
    @try("range function", [GoFunc("clauses.func7")] () => {
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var iᴛ2 in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func7.1")] (Func<ж<int32>, bool> yield) => {
            _ = yield(Ꮡa) && yield(nil);
        }, loopᴛ1)) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ5, iᴛ2);
            fmt.Println("in", Ꮡm.Value.e == nil);
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    });
    var vpʗ6 = vp;
    @try("range two", [GoFunc("clauses.func8")] () => {
        var loopᴛ2 = new golib.RangeFuncLoop();
        try { foreach (var (_, vᴛ3) in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func8.1")] (Func<nint, ж<int32>, bool> yield) => {
            yield(1, Ꮡa);
        }, loopᴛ2)) {
            global::go.golib.HeaderStore.StoreSlot(vpʗ6, vᴛ3);
        } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    });
    var filledʗ2 = filled;
    var vpʗ7 = vp;
    @try("select", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func9")] () => {
        var selᴛ1 = filledʗ2(Ꮡb);
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out var vpᴛ1): {
            global::go.golib.HeaderStore.StoreSlot(vpʗ7, vpᴛ1);
            fmt.Println("in", Ꮡm.Value.e.Value);
            break;
        }}
    });
    var filledʗ3 = filled;
    var vpʗ8 = vp;
    @try("select closed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func10")] () => {
        var ok = true;
        var selᴛ2 = filledʗ3();
        switch (builtin.trySelect(ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when selᴛ2.ꟷᐳ(out var vpᴛ2, out ok): {
            global::go.golib.HeaderStore.StoreSlot(vpʗ8, vpᴛ2);
            fmt.Println("in", Ꮡm.Value.e == nil, ok);
            break;
        }
        default: {
            break;
        }}
    });
    var vpʗ9 = vp;
    var vsʗ2 = vs;
    @try("generic range", [GoFunc("clauses.func11")] () => {
        generic.Last(vpʗ9, vsʗ2);
    });
    var filledʗ4 = filled;
    var vpʗ10 = vp;
    @try("generic select", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("clauses.func12")] () => {
        fmt.Println(generic.Receive(vpʗ10, filledʗ4(Ꮡa)));
    });

    ref var s = ref heap<slice<byte>>(out var Ꮡs);
    s = slice<byte>("hello"u8);
    ref var t = ref heap<slice<byte>>(out var Ꮡt);
    t = slice<byte>("bye"u8);
    foreach (var (_, vᴛ4) in range(slice<sliceHeader>([~Ꮡt.Reinterpret<slice<byte>, sliceHeader>()]))) {
        global::go.golib.HeaderStore.Store(Ꮡs.Reinterpret<slice<byte>, sliceHeader>(), vᴛ4);

        fmt.Println((@string)s);
    }
    var h = Ꮡs.Reinterpret<slice<byte>, sliceHeader>();
    foreach (var iᴛ3 in range(3)) {
        h.Len = iᴛ3;
    }
    fmt.Println((@string)s);
    foreach (var iᴛ4 in range(len(vs))) {
        h.Len = iᴛ4;
    }
    fmt.Println((@string)s);

    ref var y = ref heap<@string>(out var Ꮡy);
    y = "y";
    ref var z = ref heap<@string>(out var Ꮡz);
    z = "z";
    ref var i = ref heap<any>(out var Ꮡi);
    i = oldˢ;
    var e = viewOf(Ꮡi);
    foreach (var (_, vᴛ5) in range(slice<@unsafe.Pointer>([@unsafe.Pointer.FromPinnedBox(Ꮡy)]))) {
        e.data = vᴛ5; global::go.golib.HeaderStore.Commit(e);

        fmt.Println(i);
    }
    var c = new channel<@unsafe.Pointer>(1);
    c.ᐸꟷ(@unsafe.Pointer.FromPinnedBox(Ꮡz));
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out e.data): {
        global::go.golib.HeaderStore.Commit(e);
        fmt.Println(i);
        break;
    }}

    var arr = array<nint>([1, 2]);
    var view = arr[..];
    var arrays = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    arrays.ᐸꟷ(array<nint>([3, 4]));
    close(arrays);
    foreach (var iᴛ5 in arrays) {
        arr.Assign(iᴛ5);
    }
    fmt.Println(arr, view);
    nint n = default;
    foreach (var iᴛ6 in range(len(vs))) {
        n = iᴛ6;
    }
    fmt.Println(n);
}

} // end main_package

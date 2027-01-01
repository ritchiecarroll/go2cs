namespace go;

using fmt = fmt_package;
using generic = HeaderStoresHandedOn.generic_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using HeaderStoresHandedOn;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Enum /*num:int32*/;
partial struct msg {
    internal ж<Enum> e;
    internal @string name;
}
partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len, Cap;
}

internal static void set<T>(ж<T> p, T v) { assign(p, v); }

internal static void over<P>(P p, ж<int32> v)
    where P : /* ~**int32 */ ICorePointer<P, ж<int32>>
{ global::go.golib.HeaderStore.StoreSlot((p?.Box), v); }

partial interface pointerTo<T> {
    //  Type constraints: *T
    // Derived operators: none
}

internal static void through<T>(ж<T> p, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{ assign(p, v); }

internal static nint own(ж<array<nint>> pʗp, ж<array<nint>> o)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref heap(pʗp, out var Ꮡp);

    var pp = Ꮡp;
    assign(pp, o);
    return p.Value[0];
}

internal static ж<ж<int32>> field(ж<msg> m) { return m.Reinterpret<msg, ж<int32>>(); }

internal static partial void generics() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("generics.func1")] void @try(@string name, Action<ж<ж<int32>>, ж<int32>> fΔ1) {
        ref var x = ref heap<Enum>((Enum)1, out var Ꮡx);
        ref var m = ref heap<msg>(new msg(e: Ꮡx, name: "m"), out var Ꮡm);
        ref var n = ref heap<int32>((int32)7, out var Ꮡn);
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("generics.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("generics.func1.1.1")] () => {
                var r = recover(); if (r != nil) {
                    fmt.Println(name, "panic", r);
                }
            }, ref ᒐ);
            fΔ1(field(Ꮡm), Ꮡn);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        if (Ꮡm.Value.e == nil) {
            fmt.Println(name, "nil", x);
            return;
        }
        fmt.Println(name, Ꮡm.Value.e.Value, x);
    }
    @try("own", [GoFunc("generics.func2")] (ж<ж<int32>> vp, ж<int32> n) => {
        set(vp, n);
    });
    @try("own pointer", [GoFunc("generics.func3")] (ж<ж<int32>> vp, ж<int32> n) => {
        over(vp, n);
    });
    @try("pointer constraint", [GoFunc("generics.func4")] (ж<ж<int32>> vp, ж<int32> n) => {
        through(vp, n);
    });
    @try("set", [GoFunc("generics.func5")] (ж<ж<int32>> vp, ж<int32> n) => {
        generic.Set(vp, n);
    });
    @try("set if", [GoFunc("generics.func6")] (ж<ж<int32>> vp, ж<int32> n) => {
        fmt.Println(generic.SetIf(vp, n, true).Value);
    });
    @try("swap", [GoFunc("generics.func7")] (ж<ж<int32>> vp, ж<int32> nʗp) => {
        ref var n = ref heap(nʗp, out var Ꮡn);
        generic.Swap(vp, Ꮡn);
        fmt.Println(n.Value);
    });
    @try("zero", [GoFunc("generics.func8")] (ж<ж<int32>> vp, ж<int32> n) => {
        generic.Zero(vp);
    });
    @try("holder", [GoFunc("generics.func9")] (ж<ж<int32>> vp, ж<int32> n) => {
        new generic.Holder<ж<int32>>(P: vp).Set(n);
    });
    @try("holder pointer", [GoFunc("generics.func10")] (ж<ж<int32>> vp, ж<int32> n) => {
        var hΔ1 = new generic.Holder<ж<int32>>(P: vp);
        hΔ1.Put(n);
    });
    @try("each", [GoFunc("generics.func11")] (ж<ж<int32>> vp, ж<int32> n) => {
        generic.Each(slice<ж<ж<int32>>>([vp]), n);
    });
    @try("later", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("generics.func12")] (ж<ж<int32>> vp, ж<int32> n) => {
        generic.Later(vp, n)();
    });
    @try("slot", [GoFunc("generics.func13")] (ж<ж<int32>> vp, ж<int32> n) => {
        fmt.Println(generic.Slot(vp, n));
    });
    @try("ptr", [GoFunc("generics.func14")] (ж<ж<int32>> vp, ж<int32> n) => {
        generic.Ptr(vp, n);
    });
    @try("cloned", [GoFunc("generics.func15")] (ж<ж<int32>> vp, ж<int32> nʗp) => {
        ref var n = ref heap(nʗp, out var Ꮡn);
        generic.Cloned(vp, Ꮡn);
    });

    ref var b = ref heap<slice<byte>>(out var Ꮡb);
    b = slice<byte>("hello"u8);
    ref var c = ref heap<slice<byte>>(out var Ꮡc);
    c = slice<byte>("bye"u8);
    generic.Set(Ꮡb.Reinterpret<slice<byte>, sliceHeader>(), ~Ꮡc.Reinterpret<slice<byte>, sliceHeader>());
    fmt.Println((@string)b);
    b = slice<byte>("hello"u8);
    var h = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    var o = h.Value;
    o.Len = 2;
    generic.Set(h, o);
    fmt.Println((@string)b);

    ref var k = ref heap<nint>(out var Ꮡk);
    k = 1;
    ref var f = ref heap<float64>(out var Ꮡf);
    f = 2.5D;
    generic.Add(Ꮡk, 2);
    generic.Add(Ꮡf, (float64)2D);
    ref var arr = ref heap<array<nint>>(out var Ꮡarr);
    arr = array<nint>([1, 2, 3]);
    ref var brr = ref heap<array<nint>>(out var Ꮡbrr);
    brr = array<nint>([4, 5, 6]);
    generic.Set(Ꮡarr, brr);
    brr[0] = 9;
    fmt.Println(k, f, arr);
    generic.Swap(Ꮡarr, Ꮡbrr);
    ref var s = ref heap<@string>(out var Ꮡs);
    s = "a";
    ref var t = ref heap<@string>(out var Ꮡt);
    t = "b";
    generic.Swap(Ꮡs, Ꮡt);
    ref var i = ref heap<any>(out var Ꮡi);
    i = (nint)1;
    generic.Set(Ꮡi, (any)(@string)("x"u8));
    generic.Zero(Ꮡt);
    fmt.Println(arr.Clone(), brr.Clone(), s, t == ""u8, i);
    ref var e = ref heap<error>(out var Ꮡe);
    generic.Set(Ꮡe, fmt.Errorf("e"u8));
    ref var sl = ref heap<slice<nint>>(out var Ꮡsl);
    generic.Set(Ꮡsl, slice<nint>([1]));
    generic.Zero(Ꮡsl);
    fmt.Println(e, sl == nil);
    fmt.Println(own(Ꮡarr, Ꮡbrr), arr.Clone(), brr.Clone());
}

} // end main_package

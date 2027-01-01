namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

public partial struct num /*[4]byte*/;

public static void Inc(this ref num n) { n.Value[0]++; }
public static void Add(this ref num n, byte k) { n.Value[1] += k; }

public static nint Get(this num n) {
    n = n.Clone();

    return (nint)n[0] * 100 + (nint)n[1];
}

public static num Loop(this num n, nint k) {
    n = n.Clone();

    foreach (var _ᴛ1 in range(k)) {
        n.Inc();
    }
    return n.Clone();
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 1), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct pairOf {
    [FieldOffset(0)] [GoInlineArrayNamed<num>] public array4<byte> A;
    [FieldOffset(4)] [GoInlineArrayNamed<num>] public array4<byte> B;
}
[global::go.golib.GoInlineLayout(Size = 32, Align = 4), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct rec {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] [GoInlineArrayNamed<num>] public array4<byte> V;
    [FieldOffset(8)] public pairOf In;
    [FieldOffset(16)] public array2<pairOf> Ar;
}

internal static readonly ж<rec> ᏑglobalRec = new StaticBox<rec>(new rec());
internal static ref rec globalRec => ref ((StaticBox<rec>)ᏑglobalRec).ValueSlot;
internal static readonly ж<slice<rec>> Ꮡrecs = new StaticBox<slice<rec>>([new(Id: 1), new(Id: 2, V: new array4<byte>(5, 5))]);
internal static ref slice<rec> recs => ref ((StaticBox<slice<rec>>)Ꮡrecs).ValueSlot;

internal static nint local() {
    ref var r = ref heap(new rec(), out var Ꮡr);
    Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    Ꮡr.ᏑIn.ᏑB.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(3);
    Ꮡr.ᏑAr.ΔInlineArray<pairOf>().at<pairOf>(1).ᏑA.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    return new num(r.V.ΔCopy()).Get() + new num(r.In.B.ΔCopy()).Get() + new num(r.Ar[1].A.ΔCopy()).Get();
}

internal static rec param(rec rʗp) {
    ref var r = ref heap(rʗp, out var Ꮡr);

    Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    Ꮡr.ᏑIn.ᏑA.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(2);
    return r;
}

internal static void viaPtr(ж<rec> r) {
    r.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    r.ᏑIn.ᏑA.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(2);
    r.ᏑAr.ΔInlineArray<pairOf>().at<pairOf>(0).ᏑB.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
}

internal static void pin(ж<pairOf> i, byte k) {
    i.ᏑA.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    i.ᏑB.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(k);
}

internal static rec byVal(this rec rʗp) {
    ref var r = ref heap(rʗp, out var Ꮡr);

    Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    return r;
}

internal static void byPtr(this ж<rec> Ꮡr) {
    Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(9);
    Ꮡr.ᏑIn.ᏑB.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
}

internal static rec /*r*/ named() { heap<rec>(out var Ꮡr); GoFrame ᒐ = default; try {
    ref var r = ref Ꮡr.Value;

    defer(Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc, ref ᒐ);
    defer([GoFunc("named.func1")] () => {
        Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add(1);
    }, ref ᒐ);
    r.V = new array4<byte>(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡr.Value; }
internal static partial slice<nint> /*out*/ closure() { slice<nint> @out = default; GoFrame ᒐ = default; try {
    ref var r = ref heap(new rec(), out var Ꮡr);
    [GoFunc("closure.func1")] void inc() {
        Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    }
    inc();
    inc();
    var f = Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Add;
    f(4);
    var recvʗ1 = new num(r.V.ΔCopy()).Clone();
    var h = [GoWrapper("num.Get-fm")] () => recvʗ1.Get();
    Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    foreach (var i in range(3)) {
        ref var s = ref heap<rec>(new rec(V: new array4<byte>((byte)i)), out var Ꮡs);
        Ꮡs.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
        @out = append(@out, new num(s.V.ΔCopy()).Get());
        defer([GoFunc("closure.func2")] () => {
            Ꮡs.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
            fmt.Print(new num(Ꮡs.Value.V.ΔCopy()).Get(), " ");
        }, ref ᒐ);
    }
    @out = append(@out, new num(r.V.ΔCopy()).Get(), h());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }
internal static nint early(bool b) {
    if (b) {
        ref var r = ref heap(new rec(), out var Ꮡr);
        Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
        return new num(r.V.ΔCopy()).Get();
    } else {
        ref var r = ref heap<rec>((new rec(V: new array4<byte>(7))), out var Ꮡr); if (new num(r.V.ΔCopy()).Get() > 0) {
            Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
            return new num(r.V.ΔCopy()).Get();
        }
    }
    {
        ref var r = ref heap<rec>(globalRec, out var Ꮡr);
        switch (ᐧ) {
        case {} when r.Id is 0: {
            Ꮡr.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
            return new num(r.V.ΔCopy()).Get();
        }}
    }

    return 0;
}

internal partial struct locals_loc /*dyn*/ {
    /*embed*/ internal rec rec;
    internal nint n;
}

internal static void locals() {
    var b = new slice<byte>((nint)(/* unsafe.Sizeof(rec{}) */ (uintptr)32));
    var p = Ꮡ(b, 0).Reinterpret<byte, rec>();
    fmt.Println(local(), new num(param(p.Value).V.ΔCopy()).Get(), new num(p.V.ΔCopy()).Get(), new num(p.byVal().V.ΔCopy()).Get(), new num(named().V.ΔCopy()).Get(), early(true), early(false));
    viaPtr(p);
    p.byPtr();
    pin(p.ᏑIn, 6);
    pin(p.ᏑAr.ΔInlineArray<pairOf>().at<pairOf>(1), 7);
    fmt.Println(b);
    ᏑglobalRec.ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    ᏑglobalRec.byPtr();
    viaPtr(ᏑglobalRec);
    Ꮡ(recs, 1).ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    viaPtr(Ꮡ(recs, 0));
    var evalᴛ1 = new num(recs[1].V.ΔCopy()).Get();
    var evalᴛ2 = new num(recs[1].V.ΔCopy()).Loop(3);
    fmt.Println(globalRec, evalᴛ1, recs[0], evalᴛ2, new num(recs[1].V.ΔCopy()));
    fmt.Println(closure());
    var m = new map<@string, ж<rec>>{["a"] = p};
    m["a"].ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    ref var arr = ref heap<array<rec>>(new rec[]{}.array(2, () => new()), out var Ꮡarr);
    Ꮡarr.at<rec>(1).ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    ref var arr2 = ref heap<array<rec>>(arr.Clone(), out var Ꮡarr2);
    Ꮡarr2.at<rec>(1).ᏑV.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    fmt.Println(new num(p.V.ΔCopy()).Get(), new num(arr[1].V.ΔCopy()).Get(), new num(arr2[1].V.ΔCopy()).Get());
    ref var l = ref heap<locals_loc>(new locals_loc(n: 1), out var Ꮡl);
    Ꮡl.of(locals_loc.ᏑV).ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    Ꮡl.Ꮡrec.ᏑIn.ᏑA.ΔInlineArray<byte>().Reinterpret<array<byte>, num>().Inc();
    Ꮡl.of(locals_loc.Ꮡrec).byPtr();
    fmt.Println(new num(l.V.ΔCopy()).Get(), new num(l.In.A.ΔCopy()).Get(), l.In);
}

} // end main_package

namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

public partial struct mac /*[6]byte*/;

public static @string String(this mac m) {
    m = m.Clone();

    return fmt.Sprintf("%x:%x"u8, m[0], m[5]);
}

public static ж<mac> Bump(this ж<mac> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    m.Value[5]++;
    return Ꮡm;
}

public partial struct key /*[4]uint32*/;

public static uint32 /*s*/ Sum(this key k) {
    uint32 s = default;
    k = k.Clone();

    foreach (var (_, x) in range(k.ΔRangeSnapshot())) {
        s += x;
    }
    return s;
}
public static void Mix(this ref key k, key o) {
    o = o.Clone();

    foreach (var i in range(/* k */ 4)) {
        k.Value[i] ^= (uint32)(o[i]);
    }
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 4), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct frame {
    [FieldOffset(0)] [GoInlineArrayNamed<mac>] public array6<byte> To;
    [FieldOffset(6)] [GoInlineArrayNamed<mac>] public array6<byte> From;
    [FieldOffset(12)] public uint16 Kind;
    [FieldOffset(14)] public array2<byte> Pad;
    [FieldOffset(16)] [GoInlineArrayNamed<key>] public array4<uint32> K;
}

internal static readonly ж<frame> Ꮡglobal = new StaticBox<frame>(new frame());
internal static ref frame global => ref ((StaticBox<frame>)Ꮡglobal).ValueSlot;

partial struct holder {
    internal frame f;
    internal slice<frame> fs;
    internal ж<frame> p;
    internal map<@string, frame> m;
}

internal static frame ret() { return new frame(To: new array6<byte>(1, default, default, default, default, 2), K: new array4<uint32>(1, 2, 3, 4)); }

internal static void swap⁔(/*this*/ ж<frame> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    (f.To, f.From) = (f.From, f.To);
    Ꮡf.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
}

internal static mac val⁔(/*this*/ frame fʗp) {
    ref var f = ref heap(fʗp, out var Ꮡf);

    Ꮡf.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    return new mac(f.To.ΔCopy());
}

internal static (mac, error) two() { return (new mac(new byte[]{7}.array(6)), default); }

internal partial struct frames_tt /*dyn*/ {
    internal mac m;
    internal ж<key> k;
}

internal partial interface frames_type /*dyn*/ {
    @string String();
}

internal partial interface frames_typeᴛ1 /*dyn*/ {
    ж<mac> Bump();
}

internal static partial void frames() {
    var b = new slice<byte>(32);
    foreach (var iΔ1 in range(len(b))) {
        b[iΔ1] = (byte)(iΔ1 + 1);
    }
    var f = Ꮡ(b, 0).Reinterpret<byte, frame>();
    f.swap();
    var evalᴛ1 = f.val();
    var evalᴛ2 = new key(f.K.ΔCopy()).Sum();
    fmt.Println(new mac(f.To.ΔCopy()), new mac(f.From.ΔCopy()), evalᴛ1, new mac(f.To.ΔCopy()), evalᴛ2);
    ref var l = ref heap<frame>(f.Value, out var Ꮡl);
    Ꮡl.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump().Bump();
    Ꮡl.ᏑK.ΔInlineArray<uint32>().Reinterpret<array<uint32>, key>().Mix(new key(f.K.ΔCopy()));
    var evalᴛ3 = new key(l.K.ΔCopy()).Sum();
    fmt.Println(new mac(l.To.ΔCopy()), new mac(f.To.ΔCopy()), new key(l.K.ΔCopy()), evalᴛ3);
    global = f.Value;
    Ꮡglobal.ᏑFrom.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    Ꮡglobal.ᏑK.ΔInlineArray<uint32>().Reinterpret<array<uint32>, key>().Mix(new key(new uint32[]{1, 1, 1, 1}.array()));
    var evalᴛ4 = new key(global.K.ΔCopy()).Sum();
    var evalᴛ5 = new key(f.K.ΔCopy()).Sum();
    fmt.Println(new mac(global.From.ΔCopy()), evalᴛ4 == evalᴛ5);
    ref var h = ref heap<holder>(new holder(f: f.Value, fs: new slice<frame>(2, () => new()), p: f, m: new map<@string, frame>{["a"] = l}), out var Ꮡh);
    Ꮡh.Ꮡf.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    Ꮡ(h.fs, 1).ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    h.fs[1].From = h.f.To;
    h.p.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    var x = h.m["a"];
    var evalᴛ6 = new mac(h.m["a"].To.ΔCopy());
    var evalᴛ7 = new key(h.m["a"].K.ΔCopy()).Sum();
    var evalᴛ8 = new key(x.K.ΔCopy()).Sum();
    var evalᴛ9 = evalᴛ7 == evalᴛ8;
    var evalᴛ10 = ret();
    var evalᴛ11 = new mac(evalᴛ10.To.ΔCopy());
    var evalᴛ12 = ret();
    var evalᴛ13 = new key(evalᴛ12.K.ΔCopy()).Sum();
    fmt.Println(new mac(h.f.To.ΔCopy()), new mac(h.fs[1].To.ΔCopy()), new mac(h.fs[1].From.ΔCopy()), b[5], evalᴛ6, evalᴛ9, evalᴛ11, evalᴛ13);
    ref var arr = ref heap<array<frame>>(array<frame>([ret(), new(From: x.To)]), out var Ꮡarr);
    Ꮡarr.at<frame>(0).ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    nint i = 1;
    Ꮡarr.at<frame>(i).ᏑFrom.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
    foreach (var (_, vᴛ1) in range(arr.ΔRangeSnapshot())) {
        ref var a = ref heap(new frame(), out var Ꮡa);
        a = vᴛ1;

        Ꮡa.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
        fmt.Print(new mac(a.To.ΔCopy()), new mac(a.From.ΔCopy()), " ");
    }
    fmt.Println(new mac(arr[0].To.ΔCopy()), new mac(arr[1].From.ΔCopy()));
    mac t = default;
    (var tᴛ1, _) = two();
    t.Assign(tᴛ1);
    f.From = (array<byte>)t;
    var (m, err) = two();
    f.To = (array<byte>)m;
    fmt.Println(new mac(f.From.ΔCopy()), new mac(f.To.ΔCopy()), err);
    var ch = new channel<mac>(2, ChanCargo.Of(null, new nint[] { 6 }));
    ch.ᐸꟷ(new mac(f.To.ΔCopy()));
    ch.ᐸꟷ(new mac(l.To.ΔCopy()));
    f.To = (array<byte>)ᐸꟷ(ch);
    f.To[5] = 200;
    l.From = (array<byte>)ᐸꟷ(ch);
    fmt.Println(new mac(f.To.ΔCopy()), new mac(l.From.ΔCopy()), AreEqual(((any)new mac(l.From.ΔCopy())), ((any)new mac(l.To.ΔCopy()))));
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var g in range(4)) {
        Ꮡwg.Add(1);
        var fʗ1 = f;
        goǃ([GoFunc("frames.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            ref var c = ref heap<frame>(fʗ1.Value, out var Ꮡc);
            foreach (var _ᴛ1 in range(100)) {
                Ꮡc.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>().Bump();
            }
            if (g == 0) {
                global.To = c.To;
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    fmt.Println(new mac(global.To.ΔCopy()), new mac(f.To.ΔCopy()));
    var fʗ2 = f;
    func([GoFunc("frames.func2")] () => {
        var p = Ꮡl.ᏑFrom.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>();
        var q = fʗ2.ᏑFrom.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>();
        ref var pᴛ1 = ref p.Value;
        ref var qᴛ1 = ref q.Value;
        (var pᴛ2, var qᴛ2) = (q.Value.Clone(), p.Value.Clone());
        pᴛ1.Assign(pᴛ2);
        qᴛ1.Assign(qᴛ2);
        p.Bump();
        fmt.Println(new mac(Ꮡl.Value.From.ΔCopy()), q.Value.Clone(), p == Ꮡl.ᏑFrom.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>(), p.Value == new mac(Ꮡl.Value.From.ΔCopy()));
    })();
    var z = new frame();
    fmt.Println(z.To == new array6<byte>(), z == new frame(), new key(z.K.ΔCopy()), /* len(z.K) */ (nint)4, /* cap(z.To) */ (nint)6, /* unsafe.Sizeof(z.To) */ (uintptr)6, /* unsafe.Offsetof(z.K) */ (uintptr)16);
    var pk = f.ᏑK.ΔInlineArray<uint32>().at<uint32>(2);
    pk.Value = 9;
    var pf = f.ᏑFrom.ΔInlineArray<byte>().at<byte>(1);
    pf.Value = 8;
    fmt.Println(b[24..28], new mac(f.From.ΔCopy()), new key(f.K.ΔCopy()));
    var evalᴛ14 = ret();
    var tt = slice<frames_tt>([new(new mac(f.To.ΔCopy()), f.ᏑK.ΔInlineArray<uint32>().Reinterpret<array<uint32>, key>()), new(m: new mac(evalᴛ14.To.ΔCopy()))]);
    tt[0].k.Value[0] = 0;
    var evalᴛ15 = new key(f.K.ΔCopy()).Sum();
    fmt.Println(tt[0].m.Clone(), evalᴛ15, tt[1].m.Clone());
    if (((any)new mac(f.To.ΔCopy()))._<frames_type>(out var s)) {
        fmt.Println(s.String());
    }
    if (((any)(f.ᏑTo.ΔInlineArray<byte>().Reinterpret<array<byte>, mac>()))._<frames_typeᴛ1>(out _)) {
        fmt.Println("bump");
    }
}

} // end main_package

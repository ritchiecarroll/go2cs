namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct AC {
    internal array<nint> arr = new(2);
}

public static nint First(this AC c) {
    c = c.ΔClone();

    return c.arr[0];
}

internal static void show(this AC c, @string label) {
    c = c.ΔClone();

    fmt.Println(label, c.arr[0]);
}

partial struct AW {
    /*embed*/ public ж<AC> AC;
}

partial struct AV {
    internal AC inner;
}

partial struct AD {
    /*embed*/ public AW AW;
}

partial struct AE {
    /*embed*/ public AC AC;
}

internal static void report(this AC c, @string label, channel<bool> start, channel<bool> done) {
    c = c.ΔClone();

    ᐸꟷ(start);
    fmt.Println(label, c.arr[0]);
    done.ᐸꟷ(true);
}

public static nint First(this AV v) {
    v = v.ΔClone();

    return v.inner.arr[0];
}

internal static slice<AC> acs = [new(array<nint>([1, 0]))];
internal static AC recvᴛ1ʗ = acs[0].ΔClone();
internal static Func<nint> acFirst = () => recvᴛ1ʗ.First();
internal static AW aw = new AW(Ꮡ(new AC(array<nint>([2, 0]))));
internal static AC recvᴛ2ʗ = aw.AC.Value.ΔClone();
internal static Func<nint> awFirst = () => recvᴛ2ʗ.First();

internal static void deferArray() {
    GoFrame ᒐ = default;
    try {
        ref var s = ref heap<AC>(new AC(array<nint>([3, 0])), out var Ꮡs);
        var sʗ1 = s;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), sʗ1.ΔClone(), (@string)"defer array", ref ᒐ);
        s.arr[0] = 30;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void arrayCopies() {
    var w = new AW(Ꮡ(new AC(array<nint>([4, 0]))));
    var recvʗ1 = w.AC.Value.ΔClone();
    var wf = () => recvʗ1.First();
    w.arr[0] = 40;
    var vs = slice<AV>([new(new AC(array<nint>([5, 0])))]);
    var recvʗ2 = vs[0].ΔClone();
    var vf = () => recvʗ2.First();
    vs[0].inner.arr[0] = 50;
    acs[0].arr[0] = 10;
    aw.arr[0] = 20;
    fmt.Println("array copies", wf(), vf(), acFirst(), awFirst());
    deferArray();
    deferPromotedArrays();
    goPromotedArrays();
}

internal static void deferPromotedArrays() {
    GoFrame ᒐ = default;
    try {
        ref var w = ref heap<AW>(new AW(Ꮡ(new AC(array<nint>([6, 0])))), out var Ꮡw);
        var wʗ1 = w;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), wʗ1.AC.Value.ΔClone(), (@string)"defer embed", ref ᒐ);
        ref var d = ref heap<AD>(new AD(new AW(Ꮡ(new AC(array<nint>([7, 0]))))), out var Ꮡd);
        var dʗ1 = d;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), dʗ1.AW.AC.Value.ΔClone(), (@string)"defer deep embed", ref ᒐ);
        var pv = Ꮡ(new AE(new AC(array<nint>([8, 0]))));
        var pvʗ1 = pv;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), pvʗ1.Value.AC.ΔClone(), (@string)"defer value embed", ref ᒐ);
        w.arr[0] = 60;
        d.arr[0] = 70;
        pv.arr[0] = 80;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goPromotedArrays() {
    var (startW, startV, done) = (new channel<bool>(0), new channel<bool>(0), new channel<bool>(0));
    ref var w = ref heap<AW>(new AW(Ꮡ(new AC(array<nint>([9, 0])))), out var Ꮡw);
    var wʗ1 = w;
    goǃ((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.report(ᴛ1, ᴛ2, ᴛ3), wʗ1.AC.Value.ΔClone(), (@string)"go embed", startW, done);
    var pv = Ꮡ(new AE(new AC(array<nint>([11, 0]))));
    var pvʗ1 = pv;
    goǃ((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.report(ᴛ1, ᴛ2, ᴛ3), pvʗ1.Value.AC.ΔClone(), (@string)"go value embed", startV, done);
    w.arr[0] = 90;
    pv.arr[0] = 110;
    startW.ᐸꟷ(true);
    ᐸꟷ(done);
    startV.ᐸꟷ(true);
    ᐸꟷ(done);
}

} // end main_package

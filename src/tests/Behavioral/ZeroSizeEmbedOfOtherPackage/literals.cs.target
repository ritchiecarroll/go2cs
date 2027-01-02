namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using head = ZeroSizeEmbedOfOtherPackage.head_package;
using System.Runtime.InteropServices;
using ZeroSizeEmbedOfOtherPackage;
using encoding;

partial class main_package {

partial struct noCopy {
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct ownHead {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public nint N;
    [FieldOffset(8)] public nint M;
}
partial struct around {
    /*embed*/ public ZeroSizeEmbedOfOtherPackage.head_package.Head Head;
    public nint N2;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct aside {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] /*embed*/ public ZeroSizeEmbedOfOtherPackage.head_package.Exported Exported;
    [FieldOffset(8)] public nint K;
}
partial struct over /*global::go.ZeroSizeEmbedOfOtherPackage.head_package.Head*/;

// Go method set entry for 'over.Lock()', which Head promotes from an embedded field; over is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock(this ref over recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<over, head.Head>(ref recvᴛ).Lock();

// Go method set entry for 'over.Unlock()', which Head promotes from an embedded field; over is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock(this ref over recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<over, head.Head>(ref recvᴛ).Unlock();

internal static (head.Empty, nint) give() { return (new head.Empty(), 5); }

internal static T gen<T>(T v) {
    ref var w = ref heap<T>(v.ΔCopy(), out var Ꮡw);
    var p = Ꮡw;
    return p.ValueSlot.ΔCopy();
}

internal static T /*z*/ zero<T>() {
    T z = builtin.GoZero<T>();

    return z;
}

[StructLayout(LayoutKind.Explicit, Size = 16)] internal partial struct literals_type /*dyn*/ {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public head.Head H;
    [FieldOffset(8)] public nint N;
}

internal static void literals() {
    fmt.Println(new head.Head(N: 1).N, new head.Head(N: 257).N, new head.Head(N: -1).N, head.NewHead(3).N, head.NewFull(4).N);
    fmt.Println(new head.Small(B: 5, C: 6), new head.Flag(OK: true), new head.Float(F: 1.1D), new head.Two(N: 7, M: 8), new head.Middle(A: 1, B: 2, C: 3));
    fmt.Println(new head.Nested(N: 9), new head.Deep(Head: new head.Head(N: 10), K: 11), new head.Last(N: 12), new head.Exported(N: 13), new head.Exported(new head.Empty(), 14));
    fmt.Println(new head.Named(N: 15, M: 16), new head.Named(new head.Empty(), 17, new head.Empty(), 18), head.NewNamed(19), head.NewNamed2(20), new head.Mixed(N: 21), head.NewMixed(22, 23), head.NewMixed(22, 23).Sum());
    fmt.Println(new head.Array(A: array<nint>([24, 25])), new head.Text(S: "s", N: 26), new head.Generic<nint>(V: 27, N: 28), new head.Generic<@string>(V: "v", N: 29), new head.Generic<head.Head>(V: new head.Head(N: 30), N: 31), new head.Zeros(N: 32));
    fmt.Println(new over(new head.Head(N: 34)), (over)new head.Head(N: 36), (head.Head)new over(new head.Head(N: 37)));
    fmt.Println(new ownHead(N: 39, M: 40), new ownHead(new noCopy(), 41, 42), new around(new head.Head(N: 43), 44), new around(Head: new head.Head(N: 45)), new aside(Exported: new head.Exported(N: 46), K: 47));
    fmt.Println(head.NewMiddle(48, 49, 50), head.NewMiddle2(51, 52, 53));
    var (p, s, m) = (Ꮡ(new head.Head(N: 54)), slice<head.Head>([new(N: 55), new(N: 56)]), new map<@string, head.Two>{["k"] = new(N: 57, M: 58)});
    var a = new array<head.Flag>(2, () => new(nil)){[0] = new(OK: true), [1] = new(OK: true)};
    any i = new head.Head(N: 59);
    fmt.Println(p.N, s, m, a.Clone(), i, i._<head.Head>().N, AreEqual(i, ((any)new head.Head(N: 59))), new head.Head(N: 1) == new head.Head(), new literals_type(H: new head.Head(N: 60), N: 61));
    fmt.Println(/* unsafe.Sizeof(head.Head{}) */ (uintptr)8, /* unsafe.Offsetof(head.Head{}.N) */ (uintptr)0, /* unsafe.Sizeof(head.Middle{}) */ (uintptr)3);
}

internal static partial void stores() {
    ref var x = ref heap<head.Named>(new head.Named(N: 1, M: 2), out var Ꮡx);
    head.Named.ᏑE(ref x) = new head.Empty();
    (head.Named.ᏑE(ref x), head.Named.ᏑF(ref x)) = (x.F, x.E);
    nint n = default;
    (head.Named.ᏑE(ref x), n) = give();
    var y = x;
    head.Named.ᏑF(ref y) = x.E;
    y.N += n;
    var e = Ꮡx.ᏑE;
    e.Value = new head.Empty();
    var ch = new channel<head.Empty>(1);
    ch.ᐸꟷ(x.E);
    head.Named.ᏑE(ref x) = ᐸꟷ(ch);
    var evalᴛ1 = x.E.Name();
    fmt.Println(x, y, evalᴛ1);
    var xs = slice<head.Named>([x, y]);
    head.Named.ᏑE(ref xs[1]) = xs[0].F;
    (xs[0], xs[1]) = (xs[1], xs[0]);
    copy(xs, slice<head.Named>([new(N: 70, M: 71)]));
    var px = Ꮡ(xs, 1);
    head.Named.ᏑE(ref px.Value) = new head.Empty();
    head.Named.ᏑF(ref (px.Value)) = new head.Empty();
    fmt.Println(xs, px.Value);
    ref var z = ref heap<head.Exported>(new head.Exported(N: 3), out var Ꮡz);
    head.Exported.ᏑEmpty(ref z) = new head.Empty();
    ref var h = ref heap<head.Head>(head.NewHead(4), out var Ꮡh);
    h.Inc();
    var q = Ꮡh;
    q.Inc();
    q.Value = new head.Head(N: q.N + 1);
    var g = h;
    g.N = 300;
    var evalᴛ2 = gen(h);
    var evalᴛ3 = gen(new head.Two(N: 5, M: 6));
    var evalᴛ4 = zero<head.Two>();
    fmt.Println(z, h, g, evalᴛ2, evalᴛ3, evalᴛ4);
    var rv = reflect.ValueOf(Ꮡx).Elem();
    rv.Field(0).Set(reflect.ValueOf(new head.Empty()));
    rv.Field(2).SetZero();
    var rz = reflect.ValueOf(Ꮡz).Elem();
    rz.FieldByName("Empty").Set(reflect.Zero(reflect.TypeFor<head.Empty>()));
    var nw = reflect.New(reflect.TypeFor<head.Head>()).Elem();
    nw.FieldByName("N").SetInt(77);
    var nc = reflect.New(nw.Type()).Elem();
    nc.Set(nw);
    var evalᴛ5 = nc.Field(1);
    var evalᴛ6 = rv.NumField();
    fmt.Println(x, z, nw, evalᴛ5, evalᴛ6);
    ref var back = ref heap(new head.Named(), out var Ꮡback);
    var (j, _) = json.Marshal(new head.Named(N: 80, M: 81));
    var err = json.Unmarshal(slice<byte>(@"{""N"":1,""E"":{},""M"":2,""F"":{}}"u8), Ꮡback);
    fmt.Println((@string)j, back, err);
    ref var hb = ref heap(new head.Head(), out var Ꮡhb);
    err = json.Unmarshal(slice<byte>(@"{""N"":1}"u8), Ꮡhb);
    fmt.Println(hb, err);
    var o = new ownHead(N: 1, M: 2);
    ownHead.ᏑnoCopy(ref o) = new noCopy();
    [GoFunc("stores.func1")] ownHead f() => new ownHead(M: 9);
    fmt.Println(o, f(), func([GoFunc("stores.func2")] head.Head (head.Head hΔ1) => {
        hΔ1.N++;
        return hΔ1;
    })(h));
}

internal static void heads() {
    literals();
    stores();
}

} // end main_package

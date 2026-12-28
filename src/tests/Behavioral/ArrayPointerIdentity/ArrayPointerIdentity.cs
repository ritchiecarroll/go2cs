namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct Buf /*[4]nint*/;

[global::go.golib.GoInlineLayout(Size = 40, Align = 8), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct inner {
    [FieldOffset(0)] internal nint k;
    [FieldOffset(8)] internal array4<nint> arr;
}

partial struct outer {
    internal @string s;
    /*embed*/ internal inner inner;
}

partial struct big {
    internal @string name;
    internal array<array<nint>> rows = new(3, () => new(4));
}

partial interface summer {
    nint Sum();
}

public static nint Sum(this ref Buf b) { return b.Value[0] + b.Value[1] + b.Value[2] + b.Value[3]; }

internal static nint Sum(this ref inner i) { return i.k; }

internal partial struct interfaces_key /*dyn*/ {
    internal /*[4]*/ ж<array<nint>> p;
    internal summer s;
}

internal static partial void interfaces() {
    var s = slice<nint>([10, 20, 30, 40, 50]);
    summer a = new Bufжsummer(Ꮡ((Buf)array<nint>.Alias(s, 4))), b = new Bufжsummer(Ꮡ((Buf)array<nint>.Alias(s, 4))), c = new Bufжsummer(Ꮡ((Buf)array<nint>.Alias(s[1..], 4)));
    fmt.Println("methods", AreEqual(a, b), AreEqual(a, c), AreEqual(a, ((any)Ꮡ((Buf)array<nint>.Alias(s, 4)).OrTypedNil(4L))), a.Sum(), c.Sum());
    var pts = slice<inner>([new(k: 1), new(k: 2)]);
    summer f = new innerжsummer(Ꮡ(pts, 1)), g = new innerжsummer(@unsafe.Pointer.To<inner>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(pts, 0)), /* unsafe.Sizeof(pts[0]) */ (uintptr)40)));
    ref var x = ref heap<outer>(new outer(), out var Ꮡx);
    summer h = new innerжsummer(Ꮡx.Ꮡinner), i = new innerжsummer(Ꮡx.Ꮡinner);
    fmt.Println("methods over an element and a field", AreEqual(f, g), AreEqual(h, i), AreEqual(f, h));
    var m = new map<summer, nint>{[a] = 1, [f] = 2, [h] = 3};
    fmt.Println("keyed by an interface", m[b], m[c], m[g], m[i], len(m));

    ref var byPointer = ref heap(new Δsync.Map(), out var ᏑbyPointer);
    ref var byInterface = ref heap(new Δsync.Map(), out var ᏑbyInterface);
    ᏑbyPointer.Store(Ꮡ(array<nint>.Alias(s, 4)).OrTypedNil(4L), "array");
    ᏑbyInterface.Store(a, "summer");
    ᏑbyInterface.Store(h, "field");
    var (v, ok) = ᏑbyPointer.Load(Ꮡ(array<nint>.Alias(s, 4)).OrTypedNil(4L));
    var (w, found) = ᏑbyInterface.Load(b);
    var (z, field) = ᏑbyInterface.Load(i);
    var (_, other) = ᏑbyInterface.Load(c);
    var (_, loaded) = ᏑbyPointer.LoadOrStore(Ꮡ(array<nint>.Alias(s, 4)).OrTypedNil(4L), "again");
    fmt.Println("sync.Map", v, ok, w, found, z, field, other, loaded);
    var k = new map<interfaces_key, nint>{[new(Ꮡ(array<nint>.Alias(s, 4)), a)] = 7};
    fmt.Println("in a struct", k[new interfaces_key(Ꮡ(array<nint>.Alias(s, 4)), b)], new interfaces_key(Ꮡ(array<nint>.Alias(s, 4)), a) == new interfaces_key(Ꮡ(array<nint>.Alias(s, 4)), b));
}

partial struct scalars {
    internal uint64 a;
    internal uint32 b;
    internal uint32 c;
}

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct tagged {
    [FieldOffset(0)] internal uint64 hi;
    [FieldOffset(8)] internal uint64 lo;
    [FieldOffset(16)] internal array4<byte> tag;
}

internal static void rebuilt() {
    ref var k = ref heap<scalars>(new scalars(1, 2, 3), out var Ꮡk);
    var b = @unsafe.Slice(Ꮡk.Reinterpret<scalars, byte>(), /* unsafe.Sizeof(k) */ (uintptr)16);
    var p = Ꮡ(b, 0).Reinterpret<byte, scalars>();
    var m = new map<ж<scalars>, nint>{[Ꮡk] = 5};
    p.c = 9;
    fmt.Println("rebuilt", @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)) == @unsafe.Pointer.FromPinnedBox(Ꮡk), p == Ꮡk, Ꮡk == p, AreEqual(((any)p.OrTypedNil()), ((any)(Ꮡk))), m[p], k.c);
    var q = Ꮡ(b, 8).Reinterpret<byte, uint32>();
    fmt.Println("rebuilt field", q == Ꮡk.Ꮡb, Ꮡk.Ꮡb == q, q == Ꮡk.Ꮡc, q.Value);

    ref var t = ref heap<tagged>(new tagged(1, 2, new array4<byte>(3, 4, 5, 6)), out var Ꮡt);
    var tb = @unsafe.Slice(Ꮡt.Reinterpret<tagged, byte>(), /* unsafe.Sizeof(t) */ (uintptr)24);
    var r = Ꮡ(tb, 0).Reinterpret<byte, tagged>();
    var n = new map<any, nint>{[Ꮡt] = 6};
    r.tag[1] = 7;
    fmt.Println("rebuilt over an array", r == Ꮡt, Ꮡt == r, n[r.OrTypedNil()], t.tag[1], tb[16..20]);

    var ks = slice<scalars>([new(a: 1), new(a: 2)]);
    var kb = @unsafe.Slice(Ꮡ(ks, 0).Reinterpret<scalars, byte>(), 32);
    var e = Ꮡ(kb, 16).Reinterpret<byte, scalars>();
    fmt.Println("rebuilt element", e == Ꮡ(ks, 1), Ꮡ(ks, 1) == e, e == Ꮡ(ks, 0), e.a);
}

internal static void lengths() {
    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3, 4]), out var Ꮡa);
    var s = slice<nint>([1, 2, 3, 4]);
    ref var v = ref heap<outer>(new outer(), out var Ꮡv);
    compare("one length", Ꮡ(array<nint>.Alias(a[..], 4)).OrTypedNil(4L), Ꮡa);
    compare("two lengths", Ꮡ(array<nint>.Alias(a[..2], 2)).OrTypedNil(2L), Ꮡa);
    compare("two windows", Ꮡ(array<nint>.Alias(s[..2], 2)).OrTypedNil(2L), Ꮡ(array<nint>.Alias(s, 4)).OrTypedNil(4L));
    compare("no elements and two", array<nint>.AliasPointer(s[..0], 0).OrTypedNil(0L), Ꮡ(array<nint>.Alias(s, 2)).OrTypedNil(2L));
    compare("a field", Ꮡ(array<nint>.Alias(Ꮡv.of(outer.Ꮡarr).ΔInlineSlice<nint>()[..2], 2)).OrTypedNil(2L), Ꮡv.of(outer.Ꮡarr).ΔInlineArray<nint>());
    compare("moved, one length", @unsafe.Pointer.ToArray<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(1)), -8), 4).OrTypedNil(4L), Ꮡa);
    compare("moved, two lengths", @unsafe.Pointer.ToArray<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), -8), 2).OrTypedNil(2L), Ꮡ(array<nint>.Alias(s, 4)).OrTypedNil(4L));
    ref var k = ref heap<scalars>(new scalars(1, 2, 3), out var Ꮡk);
    compare("over a struct", @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡk), 1).OrTypedNil(1L), @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡk), 2).OrTypedNil(2L));
    compare("over a struct, one length", @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡk), 2).OrTypedNil(2L), @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡk), 2).OrTypedNil(2L));
    ref var named = ref heap(new Buf(), out var Ꮡnamed);
    compare("another array type", Ꮡnamed.Reinterpret<Buf, array<nint>>(), Ꮡ(array<nint>.Alias(named[..], 4)).OrTypedNil(4L));
    compare("another array type, moved", Ꮡnamed.Reinterpret<Buf, array<nint>>(), @unsafe.Pointer.ToArray<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡnamed.at<nint>(1)), -8), 4).OrTypedNil(4L));
    compare("and back", (Ꮡnamed.Reinterpret<Buf, array<nint>>()).Reinterpret<array<nint>, Buf>(), Ꮡnamed);
    compare("nil", ж<array<nint>>.NilBoxOfDims(2L), ж<array<nint>>.NilBoxOfDims(4L));
    var (p, moved) = (Ꮡa, @unsafe.Pointer.ToArray<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(1)), -8), 4));
    fmt.Println("a moved key", p == moved, GoReflect.WithMapKeyDims(new map<ж<array<nint>>, nint>{[p] = 1}, 4)[moved], GoReflect.WithMapKeyDims(new map<ж<array<nint>>, nint>{[moved] = 1}, 4)[p]);
}

internal static void compare(@string name, any x, any y) {
    var m = new map<any, nint>{[x] = 1};
    ref var s = ref heap(new Δsync.Map(), out var Ꮡs);
    Ꮡs.Store(x, (nint)1);
    var (_, ok) = Ꮡs.Load(y);
    var found = false;
    switch (x) {
    case var ᴛ when AreEqual(ᴛ, y): {
        found = true;
        break;
    }}

    fmt.Println("lengths:", name, AreEqual(x, y), AreEqual(y, x), m[y], ok, found);
}

internal static bool same(/*[4]*/ ж<array<nint>> p, /*[4]*/ ж<array<nint>> q) { return p == q; }

internal static void typed() {
    ref var a = ref heap(new array<nint>(4), out var Ꮡa);
    var s = slice<nint>([10, 20, 30, 40, 50]);
    var (p, q, w) = (Ꮡ(array<nint>.Alias(s, 4)), Ꮡ(array<nint>.Alias(s, 4)), Ꮡ(array<nint>.Alias(s[1..], 4)));
    fmt.Println("slice", p == q, p == w, same(p, q), p != q);
    fmt.Println("variable", Ꮡ(array<nint>.Alias(a[..], 4)) == Ꮡa, Ꮡa == Ꮡa, p == Ꮡa);
    var b = Ꮡ((Buf)array<nint>.Alias(s, 4));
    fmt.Println("defined", b == Ꮡ((Buf)array<nint>.Alias(s, 4)), b.Reinterpret<Buf, array<nint>>() == p, b == Ꮡ((Buf)array<nint>.Alias(s[1..], 4)));
    ref var named = ref heap(new Buf(), out var Ꮡnamed);
    fmt.Println("defined variable", Ꮡ((Buf)array<nint>.Alias(named[..], 4)) == Ꮡnamed, Ꮡnamed.Reinterpret<Buf, array<nint>>() == Ꮡ(array<nint>.Alias(named[..], 4)));
    ref var c = ref heap<array<nint>>(a.Clone(), out var Ꮡc);
    fmt.Println("copy", Ꮡc == Ꮡa, Ꮡ(array<nint>.Alias(c[..], 4)) == Ꮡa);

    ref var x = ref heap<outer>(new outer(s: "x"), out var Ꮡx);
    fmt.Println("field", Ꮡ(array<nint>.Alias(Ꮡx.of(outer.Ꮡarr).ΔInlineSlice<nint>()[..], 4)) == Ꮡx.of(outer.Ꮡarr).ΔInlineArray<nint>(), Ꮡx.of(outer.Ꮡarr).ΔInlineArray<nint>() == Ꮡx.Ꮡinner.Ꮡarr.ΔInlineArray<nint>(), Ꮡ(array<nint>.Alias(Ꮡx.of(outer.Ꮡarr).ΔInlineSlice<nint>()[..], 4)) == Ꮡa);
    ref var g = ref heap(new array<array<nint>>(2, () => new(4)), out var Ꮡg);
    fmt.Println("element", Ꮡ(array<nint>.Alias(g[1][..], 4)) == Ꮡg.at<array<nint>>(1), Ꮡ(array<nint>.Alias(g[1][..], 4)) == Ꮡg.at<array<nint>>(0));
    var h = slice<big>([new(name: "h")]);
    fmt.Println("nested", Ꮡ(array<nint>.Alias(h[0].rows[2][..], 4)) == Ꮡ(h, 0).at(big.Ꮡrows, 2), Ꮡ(h, 0).at(big.Ꮡrows, 2) == Ꮡ(h, 0).at(big.Ꮡrows, 1));
    var str = slice<@string>(["a", "b", "c"]);
    fmt.Println("strings", Ꮡ(array<@string>.Alias(str[1..], 2)) == Ꮡ(array<@string>.Alias(str[1..], 2)), Ꮡ(array<@string>.Alias(str[1..], 2)) == Ꮡ(array<@string>.Alias(str, 2)));
    ж<array<nint>> nilp = ж<array<nint>>.NilBoxOfDims(4L);
    fmt.Println("nil", nilp == nil, p == nil, nilp == p, nilp == ж<array<nint>>.NilBoxOfDims(4L));
    any i = p.OrTypedNil(4L), j = q.OrTypedNil(4L);
    fmt.Println("interface", AreEqual(i, j), AreEqual(i, ((any)w.OrTypedNil(4L))), AreEqual(i, ((any)b.OrTypedNil(4L))));
    (i, j) = (Ꮡx.of(outer.Ꮡarr).ΔInlineArray<nint>(), Ꮡ(array<nint>.Alias(Ꮡx.of(outer.Ꮡarr).ΔInlineSlice<nint>()[..], 4)).OrTypedNil(4L));
    fmt.Println("interface over a field", AreEqual(i, j), AreEqual(((any)(Ꮡg.at<array<nint>>(1))), ((any)Ꮡ(array<nint>.Alias(g[1][..], 4)).OrTypedNil(4L))), AreEqual(i, ((any)(Ꮡg.at<array<nint>>(1)))));
}

internal static void maps() {
    var s = slice<nint>([10, 20, 30, 40, 50]);
    var p = Ꮡ(array<nint>.Alias(s, 4));
    var m = GoReflect.WithMapKeyDims(new map<ж<array<nint>>, @string>{[p] = "p"}, 4);
    m[Ꮡ(array<nint>.Alias(s[1..], 4))] = "w";
    fmt.Println("map", m[Ꮡ(array<nint>.Alias(s, 4))], m[Ꮡ(array<nint>.Alias(s[1..], 4))], len(m));
    p.Assign(array<nint>([1, 2, 3, 4]));
    fmt.Println("after a whole assignment", m[p], m[Ꮡ(array<nint>.Alias(s, 4))], s);
    (p).Assign(array<nint>([5, 6, 7, 8]));
    fmt.Println("after an unsafe store", m[p], s);

    ref var lazy = ref heap(new Buf(), out var Ꮡlazy);
    var k = GoReflect.WithMapKeyDims(new map<ж<Buf>, @string>{[Ꮡlazy] = "lazy"}, 4);
    lazy[1] = 5;
    fmt.Println("a zero array", k[Ꮡlazy], k[Ꮡ((Buf)array<nint>.Alias(lazy[..], 4))]);

    ref var x = ref heap<outer>(new outer(), out var Ꮡx);
    var f = new map<any, nint>{[Ꮡx.of(outer.Ꮡarr).ΔInlineArray<nint>()] = 1};
    x.arr[0] = 3;
    x.inner = new inner(k: 1, arr: new array4<nint>(9));
    fmt.Println("a field", f[Ꮡ(array<nint>.Alias(Ꮡx.of(outer.Ꮡarr).ΔInlineSlice<nint>()[..], 4)).OrTypedNil(4L)], f[Ꮡx.of(outer.Ꮡarr).ΔInlineArray<nint>()], len(f));
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] internal partial struct unsafePointers_head /*dyn*/ {
    [FieldOffset(0)] internal array4<nint> arr;
}

internal static void unsafePointers() {
    ref var a = ref heap(new array<nint>(4), out var Ꮡa);
    var s = slice<nint>([10, 20, 30, 40, 50]);
    var (p, w) = (Ꮡ(array<nint>.Alias(s, 4)), Ꮡ(array<nint>.Alias(s[1..], 4)));
    fmt.Println("unsafe", @unsafe.Pointer.FromPinnedBox(Ꮡa) == @unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0)), @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)),
        @unsafe.Pointer.FromPinnedBox(w) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), @unsafe.Pointer.FromPinnedBox(w) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)));
    fmt.Println("moved", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), /* unsafe.Sizeof(s[0]) */ (uintptr)8) == @unsafe.Pointer.FromPinnedBox(w),
        @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡa), 2 * /* unsafe.Sizeof(a[0]) */ (uintptr)8) == @unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(2)));
    nint word = (nint)/* unsafe.Sizeof(s[0]) */ (uintptr)8;
    var (up, down) = (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), 2 * word)), @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(w), -word)));
    fmt.Println("a moved element", up == Ꮡ(s, 2), down == Ꮡ(s, 0), up == Ꮡ(s, 1), up == w.at<nint>(1), AreEqual(((any)up.OrTypedNil()), ((any)(Ꮡ(s, 2)))));
    var mv = new map<ж<nint>, @string>{[Ꮡ(s, 2)] = "s[2]", [down] = "s[0]"};
    mv[Ꮡ(s, 0)] += "!"u8;
    var pts = slice<inner>([new(), new()]);
    fmt.Println("moved keys", mv[up], mv[down], len(mv), Ꮡ(pts, 1).Reinterpret<inner, nint>() == Ꮡ(pts, 1).Ꮡk);
    var um = new map<@unsafe.Pointer, nint>{[@unsafe.Pointer.FromPinnedBox(Ꮡa)] = 1, [@unsafe.Pointer.FromPinnedBox(w)] = 2};
    fmt.Println("unsafe map", um[@unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0))], um[@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1))]);
    ref var first = ref heap<inner>(new inner(), out var Ꮡfirst);
    ref var head = ref heap<unsafePointers_head>(new unsafePointers_head(), out var Ꮡhead);
    fmt.Println("struct", @unsafe.Pointer.FromPinnedBox(Ꮡfirst) == @unsafe.Pointer.FromPinnedBox(Ꮡfirst.Ꮡk), @unsafe.Pointer.FromPinnedBox(Ꮡhead) == @unsafe.Pointer.FromPinnedBox(Ꮡhead.of(unsafePointers_head.Ꮡarr).ΔInlineArray<nint>()));
    var bs = slice<byte>([1, 2, 3, 4, 5, 6, 7, 8]);
    var bw = Ꮡ(array<byte>.Alias(bs[4..], 4));
    fmt.Println("another type", @unsafe.Pointer.FromPinnedBox(bw.Reinterpret<array<byte>, uint32>()) == @unsafe.Pointer.FromPinnedBox(bw), @unsafe.Pointer.FromPinnedBox(bw.Reinterpret<array<byte>, uint32>()) == @unsafe.Pointer.FromPinnedBox(Ꮡ(bs, 4)));

    var str = slice<@string>(["a", "b", "c"]);
    var sw = Ꮡ(array<@string>.Alias(str[1..], 2));
    var n = (uintptr)sw;
    fmt.Println("strings", @unsafe.Pointer.FromPinnedBox(sw) == @unsafe.Pointer.FromPinnedBox(Ꮡ(str, 1)), n == (uintptr)Ꮡ(str, 1));
    fmt.Println("strings by number", ~@unsafe.Pointer.To<@string>((@unsafe.Pointer)n), (@unsafe.Pointer.ToArrayOf<@string>((@unsafe.Pointer)n, 2)).Value[1], ~@unsafe.Pointer.To<@string>((@unsafe.Pointer)(n + /* unsafe.Sizeof(str[0]) */ (uintptr)16)));
}

internal static void main() {
    typed();
    interfaces();
    rebuilt();
    lengths();
    maps();
    unsafePointers();
}

} // end main_package

namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using sync;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct E {
    internal nint a, b;
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 2), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct S_in /*dyn*/ {
    [FieldOffset(0)] internal byte x;
    [FieldOffset(2)] internal array3<uint16> arr;
}

partial struct S {
    internal nint n;
    internal array<nint> arr = new(4);
    internal array<array<int32>> m = new(2, () => new(3));
    internal array<E> e = new(2);
    internal S_in @in;
}

[global::go.golib.GoInlineLayout(Size = 40, Align = 8), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct F {
    [FieldOffset(0)] internal array4<nint> arr;
    [FieldOffset(32)] internal nint n;
}

partial struct R {
    internal @string s;
    internal array<nint> arr = new(4);
    internal array<ж<nint>> ps = new(2);
    internal array<@string> ss = new(2);
}

partial struct N {
    /*embed*/ public F F;
    internal R r;
}

partial struct slot {
    internal @unsafe.Pointer p;
}

public static @unsafe.Pointer P<T>(ж<T> p) { return @unsafe.Pointer.FromPinnedBox(p); }

internal static void line(@string name, params ꓸꓸꓸany vʗp) {
    var v = vʗp.sslice();

    fmt.Println(appendꓸꓸꓸ(slice<any>([name]), v).ꓸꓸꓸ);
}

internal static readonly ж<S> Ꮡg = new StaticBox<S>(new S());
internal static ref S g => ref ((StaticBox<S>)Ꮡg).ValueSlot;
internal static readonly ж<array<nint>> Ꮡga = new StaticBox<array<nint>>(new array<nint>(3));
internal static ref array<nint> ga => ref ((StaticBox<array<nint>>)Ꮡga).ValueSlot;

internal static void variables() {
    ref var arr = ref heap(new array<nint>(4), out var Ꮡarr);
    var h = Ꮡ(new array<nint>(4));
    var s = new slice<nint>(5);
    line("var", Ꮡarr.at<nint>(0) == Ꮡarr.Reinterpret<array<nint>, nint>(), @unsafe.Pointer.FromPinnedBox(Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡarr.at<nint>(0)), P(Ꮡarr) == P(Ꮡarr.at<nint>(0)));
    line("heap", h.at<nint>(0) == h.Reinterpret<array<nint>, nint>(), @unsafe.Pointer.FromPinnedBox(h) == @unsafe.Pointer.FromPinnedBox(h.at<nint>(0)), P(h) == P(h.at<nint>(0)));
    line("slice", Ꮡ(s, 0) == (Ꮡ(array<nint>.Alias(s, 5))).Reinterpret<array<nint>, nint>(), @unsafe.Pointer.FromPinnedBox(Ꮡ(array<nint>.Alias(s, 5))) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(array<nint>.Alias(s[1..], 2))) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)));
    line("global", @unsafe.Pointer.FromPinnedBox(Ꮡga) == @unsafe.Pointer.FromPinnedBox(Ꮡga.at<nint>(0)), Ꮡga.at<nint>(0) == Ꮡga.Reinterpret<array<nint>, nint>(), @unsafe.Pointer.FromPinnedBox(Ꮡg.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡg.at(S.Ꮡarr, 0)));

    ref var k = ref heap<slot>(new slot(@unsafe.Pointer.FromPinnedBox(Ꮡarr.at<nint>(0))), out var Ꮡk);
    ref var v = ref heap<nint>(5, out var Ꮡv);
    line("cas", atomic.CompareAndSwapPointer(Ꮡk.Ꮡp, @unsafe.Pointer.FromPinnedBox(Ꮡarr.Reinterpret<array<nint>, nint>()), @unsafe.Pointer.FromPinnedBox(Ꮡv)), k.p == @unsafe.Pointer.FromPinnedBox(Ꮡv));
    k.p = @unsafe.Pointer.FromPinnedBox(Ꮡarr);
    line("cas2", atomic.CompareAndSwapPointer(Ꮡk.Ꮡp, @unsafe.Pointer.FromPinnedBox(Ꮡarr.at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡv)), k.p == @unsafe.Pointer.FromPinnedBox(Ꮡv));
}

internal static void fields() {
    ref var x = ref heap(new S(), out var Ꮡx);
    var p = Ꮡ(new S());
    line("field", @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0)), @unsafe.Pointer.FromPinnedBox(p.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(p.at(S.Ꮡarr, 0)), P(Ꮡx.Ꮡarr) == P(Ꮡx.at(S.Ꮡarr, 0)));
    line("add", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), 8) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 1)), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx), 8 + 24) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 3)));
    line("typed", Ꮡ(array<nint>.Alias(x.arr[..], 4)) == Ꮡx.Ꮡarr, @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), 8)) == Ꮡx.at(S.Ꮡarr, 1), Ꮡx.Ꮡarr.Reinterpret<array<nint>, nint>() == Ꮡx.at(S.Ꮡarr, 0));
    line("window", @unsafe.Pointer.FromPinnedBox(Ꮡ(array<nint>.Alias(x.arr[..], 4))) == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), @unsafe.Pointer.FromPinnedBox(Ꮡ(array<nint>.Alias(x.arr[1..], 2))) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 1)));
    line("inner", @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡin.of(S_in.Ꮡarr).ΔInlineArray<uint16>()) == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡin.of(S_in.Ꮡarr).ΔInlineArray<uint16>().at<uint16>(0)), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡin), 2) == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡin.of(S_in.Ꮡarr).ΔInlineArray<uint16>().at<uint16>(0)));
    line("structs", @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡe) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡe, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡe) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡe, 0).Ꮡa), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡe), 24) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡe, 1).Ꮡb));
    line("nested", @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡm) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡm) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 0).at<int32>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 1)) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 1).at<int32>(0)));

    ref var f = ref heap(new F(), out var Ꮡf);
    line("first", @unsafe.Pointer.FromPinnedBox(Ꮡf) == @unsafe.Pointer.FromPinnedBox(Ꮡf.Ꮡarr.ΔInlineArray<nint>()), @unsafe.Pointer.FromPinnedBox(Ꮡf) == @unsafe.Pointer.FromPinnedBox(Ꮡf.Ꮡarr.ΔInlineArray<nint>().at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡf.Ꮡarr.ΔInlineArray<nint>()) == @unsafe.Pointer.FromPinnedBox(Ꮡf.Ꮡarr.ΔInlineArray<nint>().at<nint>(0)));

    ref var n = ref heap(new N(), out var Ꮡn);
    line("embed", @unsafe.Pointer.FromPinnedBox(Ꮡn) == @unsafe.Pointer.FromPinnedBox(Ꮡn.of(N.Ꮡarr).ΔInlineArray<nint>().at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡn.ᏑF) == @unsafe.Pointer.FromPinnedBox(Ꮡn.of(N.Ꮡarr).ΔInlineArray<nint>()), @unsafe.Pointer.FromPinnedBox(Ꮡn.Ꮡr.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡn.Ꮡr.at(R.Ꮡarr, 0)));

    var r = Ꮡ(new R());
    line("refs", @unsafe.Pointer.FromPinnedBox(r.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(r.at(R.Ꮡarr, 0)), @unsafe.Pointer.FromPinnedBox(r.Ꮡps) == @unsafe.Pointer.FromBox(r.at(R.Ꮡps, 0)), @unsafe.Pointer.FromPinnedBox(r.Ꮡss) == @unsafe.Pointer.FromPinnedBox(r.at(R.Ꮡss, 0)), @unsafe.Pointer.FromPinnedBox(r) == @unsafe.Pointer.FromPinnedBox(r.Ꮡs));
}

internal static void elements() {
    var xs = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(3)), 3);
    ref var ys = ref heap<array<array<nint>>>(new array<nint>[]{}.array(2, () => new(3)), out var Ꮡys);
    var st = new slice<S>(2, () => new());
    line("elem", @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 0)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 0).at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 1)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 1).at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡys.at<array<nint>>(1)) == @unsafe.Pointer.FromPinnedBox(Ꮡys.at<array<nint>>(1).at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡys) == @unsafe.Pointer.FromPinnedBox(Ꮡys.at<array<nint>>(0).at<nint>(0)));
    line("elemfield", @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 1).Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 1).at(S.Ꮡarr, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 1).at(S.Ꮡm, 1)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 1).at(S.Ꮡm, 1).at<int32>(0)));
    line("unequal", @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 0)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(xs, 1).at<nint>(0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 0).Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 1).at(S.Ꮡarr, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 0).Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡ(st, 0).at(S.Ꮡarr, 1)));
}

internal static void keys() {
    ref var x = ref heap(new S(), out var Ꮡx);
    var seen = new map<@unsafe.Pointer, @string>{[@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr)] = "arr", [@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 1))] = "m1"};
    line("map", seen[@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0))], seen[@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 1))] == "", seen[@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡm, 1).at<int32>(0))]);

    var other = new map<@unsafe.Pointer, @string>{[@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 2))] = "two"};
    line("map2", other[@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), 16)], other[@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr)] == "");

    any a = @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), b = @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0));
    line("any", AreEqual(a, b));

    x.arr.Assign(array<nint>([1, 2, 3, 4]));
    line("after store", @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0)), seen[@unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0))]);

    ref var y = ref heap<S>(x.ΔClone(), out var Ꮡy);
    line("copy", @unsafe.Pointer.FromPinnedBox(Ꮡy.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡx.at(S.Ꮡarr, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡy.Ꮡarr) == @unsafe.Pointer.FromPinnedBox(Ꮡy.at(S.Ꮡarr, 0)));

    var sl = x.arr[..];
    line("kept", @unsafe.Pointer.FromPinnedBox(Ꮡ(sl, 0)) == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(sl)) == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), (uintptr)Ꮡx.at(S.Ꮡarr, 3) - (uintptr)Ꮡx.Ꮡarr);
}

internal static void main() {
    variables();
    fields();
    elements();
    keys();
    stores();
}

} // end main_package

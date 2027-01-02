namespace go;

using fmt = fmt_package;
using strings = strings_package;
using @unsafe = unsafe_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct cell {
    internal nint n;
    internal array<nint> a = new(2);
}

internal static slice<@string> trace;

internal static T mark<T>(@string name, T x) {
    x = x.ΔCopy();

    trace = append(trace, name);
    return x;
}

internal static void show(@string name, params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.slice();

    fmt.Println(name, strings.Join(trace, " "), values);
    trace = default;
}

internal static (A, B) two<A, B>(A a, B b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    trace = append(trace, (@string)"two");
    return (a, b);
}

partial struct places_p<T> /*dyn*/ {
    internal T v;
}

partial struct places<T> {
    internal slice<T> s;
    internal map<nint, T> m;
    internal ж<places_p<T>> p;
    internal /*[2]*/ ж<array<T>> q;
}

internal static places<T> newPlaces<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T zero = GoArrayZero.Of<T, Tᴀ>();
    return new places<T>(new slice<T>(2, () => GoArrayZero.Of<T, Tᴀ>()), new map<nint, T>{}, Ꮡ(new places_p<T>(zero.ΔCopy())), Ꮡ(new array<T>(2, () => GoArrayZero.Of<T, Tᴀ>())));
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void show⁔<T>(/*this*/ places<T> p, @string name, nint x) { show(name, x, p.s, p.m, p.p.Value.ΔClone(), p.q.Value.Clone()); }

internal static partial void arrays() {
    var n = new slice<nint>(2);
    ref var x = ref heap<places<array<nint>>>(out var Ꮡx);
    x = newPlaces<array<nint>, ᴀ2>();
    var (a, b) = (array<nint>([1, 2]), array<nint>([3, 4]));

    var evalᴛ1 = mark("n", n);
    var evalᴛ2 = mark<nint>("i", 1);
    ref var valᴛ1 = ref mark("s", x.s)[mark<nint>("j", 1)];
    (evalᴛ1[evalᴛ2], var valᴛ2) = (mark<nint>("v", 5), mark("w", a));
    valᴛ1.Assign(valᴛ2);
    x.show("element", n[1]);
    var evalᴛ3 = mark("n", n);
    var evalᴛ4 = mark<nint>("i", 0);
    ref var valᴛ3 = ref mark("p", x.p).Value.v;
    (evalᴛ3[evalᴛ4], var valᴛ4) = (mark<nint>("v", 6), mark("w", a));
    valᴛ3.Assign(valᴛ4);
    x.show("field", n[0]);
    var evalᴛ5 = mark("n", n);
    var evalᴛ6 = mark<nint>("i", 1);
    var valᴛ5 = mark("q", Ꮡ(x.s, 0));
    (evalᴛ5[evalᴛ6], var valᴛ6) = (mark<nint>("v", 7), mark("w", b));
    valᴛ5.Assign(valᴛ6);
    x.show("pointer", n[1]);
    var evalᴛ7 = mark("n", n);
    var evalᴛ8 = mark<nint>("i", 1);
    ref var valᴛ7 = ref mark("q", x.q).Value[mark<nint>("j", 1)];
    (evalᴛ7[evalᴛ8], var valᴛ8) = (mark<nint>("v", 8), mark("w", b));
    valᴛ7.Assign(valᴛ8);
    x.show("array element", n[1]);
    (mark("n", n)[mark<nint>("i", 1)], mark("m", x.m)[mark<nint>("j", 1)]) = (mark<nint>("v", 9), mark("w", b));
    x.show("map element", n[1]);

    ref var valᴛ9 = ref mark("s", x.s)[mark<nint>("j", 1)];
    ref var valᴛ11 = ref mark("n", n)[mark<nint>("i", 1)];
    (var valᴛ10, nint valᴛ12) = (mark("w", b), mark<nint>("v", 10));
    valᴛ9.Assign(valᴛ10);
    valᴛ11 = valᴛ12;
    x.show("array first", n[1]);

    var evalᴛ9 = mark("n", n);
    var evalᴛ10 = mark<nint>("i", 1);
    ref var valᴛ13 = ref mark("s", x.s)[mark<nint>("j", 1)];
    (evalᴛ9[evalᴛ10], var valᴛ14) = two<nint, array<nint>>(11, a);
    valᴛ13.Assign(valᴛ14);
    x.show("two results", n[1]);
    var evalᴛ11 = mark("n", n);
    var evalᴛ12 = mark<nint>("i", 1);
    ref var valᴛ15 = ref mark("s", x.s)[mark<nint>("j", 0)];
    (evalᴛ11[evalᴛ12], var valᴛ16) = (mark<nint>("v", 12), b.Clone());
    valᴛ15.Assign(valᴛ16);
    x.show("a value with no call", n[1]);

    foreach (var (keyᴛ1, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{a.Clone(), b.Clone()}.slice(), 2))) {
        var valueᴛ1 = vᴛ1.Clone();

        var evalᴛ13 = mark("n", n);
        var evalᴛ14 = mark<nint>("i", 1);
        ref var valᴛ17 = ref mark("s", x.s)[mark<nint>("j", 1)];
        (evalᴛ13[evalᴛ14], var valᴛ18) = (keyᴛ1, valueᴛ1.Clone());
        valᴛ17.Assign(valᴛ18);
    }
    x.show("range", n[1]);
    foreach (var (keyᴛ2, vᴛ2) in GoReflect.WithMapElemDims(new map<nint, array<nint>>{[7] = a.Clone()}, 2)) {
        var valueᴛ2 = vᴛ2.Clone();

        var evalᴛ15 = mark("n", n);
        var evalᴛ16 = mark<nint>("i", 0);
        ref var valᴛ19 = ref mark("p", x.p).Value.v;
        (evalᴛ15[evalᴛ16], var valᴛ20) = (keyᴛ2, valueᴛ2.Clone());
        valᴛ19.Assign(valᴛ20);
    }
    x.show("range over a map", n[0]);

    nint i = 0;
    [GoFunc("arrays.func1")] nint next(@string name) {
        trace = append(trace, name);
        i++;
        return i - 1;
    }
    var evalᴛ17 = next("i");
    ref var xᴛ1 = ref x.s[next("j")];
    (n[evalᴛ17], var xᴛ2) = (13, a.Clone());
    xᴛ1.Assign(xᴛ2);
    x.show("one counter", n[0]);
}

internal static void generic<T, Tᴀ>(@string name, T a, T b)
    where Tᴀ : IGoArrayDims
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    var (n, x) = (new slice<nint>(2), newPlaces<T, Tᴀ>());

    var evalᴛ1 = mark("n", n);
    var evalᴛ2 = mark<nint>("i", 1);
    ref var valᴛ1 = ref mark("s", x.s)[mark<nint>("j", 1)];
    (evalᴛ1[evalᴛ2], var valᴛ2) = (mark<nint>("v", 5), mark("w", a));
    assign(ref valᴛ1, valᴛ2);
    var evalᴛ3 = mark("n", n);
    var evalᴛ4 = mark<nint>("i", 0);
    ref var valᴛ3 = ref mark("p", x.p).Value.v;
    (evalᴛ3[evalᴛ4], var valᴛ4) = two<nint, T>(6, b);
    assign(ref valᴛ3, valᴛ4);
    x.show(name, n[0]);

    foreach (var (keyᴛ1, valueᴛ1) in range(slice<T>([a.ΔCopy(), b.ΔCopy()]))) {
        var evalᴛ5 = mark("n", n);
        var evalᴛ6 = mark<nint>("i", 1);
        ref var valᴛ5 = ref mark("q", x.q).Value[mark<nint>("j", 1)];
        (evalᴛ5[evalᴛ6], var valᴛ6) = (keyᴛ1, valueᴛ1.ΔCopy());
        assign(ref valᴛ5, valᴛ6);
    }
    x.show(name + " in a range"u8, n[1]);
}

internal static void several() {
    var (n, s) = (new slice<nint>(2), GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2));
    var (a, b) = (array<nint>([1, 2]), array<nint>([3, 4]));

    var evalᴛ1 = mark("n", n);
    var evalᴛ2 = mark<nint>("i", 0);
    var evalᴛ3 = mark("s", s);
    var evalᴛ4 = mark<nint>("j", 0);
    ref var valᴛ1 = ref evalᴛ3[evalᴛ4];
    ref var valᴛ3 = ref mark("o", n)[mark<nint>("k", 1)];
    (evalᴛ1[evalᴛ2], var valᴛ2, nint valᴛ4) = (1, a.Clone(), 2);
    valᴛ1.Assign(valᴛ2);
    valᴛ3 = valᴛ4;
    show("middle", n, s.OrTypedNil(2L));
    var evalᴛ5 = mark("n", n);
    var evalᴛ6 = mark<nint>("i", 0);
    var evalᴛ7 = mark("o", n);
    var evalᴛ8 = mark<nint>("k", 1);
    ref var valᴛ5 = ref mark("s", s)[mark<nint>("j", 0)];
    (evalᴛ5[evalᴛ6], evalᴛ7[evalᴛ8], var valᴛ6) = (3, 4, b.Clone());
    valᴛ5.Assign(valᴛ6);
    show("end", n, s.OrTypedNil(2L));
    ref var valᴛ7 = ref mark("s", s)[mark<nint>("j", 0)];
    ref var valᴛ9 = ref mark("n", n)[mark<nint>("i", 0)];
    ref var valᴛ11 = ref mark("t", s)[mark<nint>("k", 1)];
    (var valᴛ8, nint valᴛ10, var valᴛ12) = (a.Clone(), 5, b.Clone());
    valᴛ7.Assign(valᴛ8);
    valᴛ9 = valᴛ10;
    valᴛ11.Assign(valᴛ12);
    show("twice", n, s.OrTypedNil(2L));
    ref var valᴛ13 = ref mark("s", s)[mark<nint>("j", 0)];
    ref var valᴛ15 = ref mark("n", n)[mark<nint>("i", 0)];
    ref var valᴛ17 = ref mark("t", s)[mark<nint>("k", 0)][mark<nint>("l", 1)];
    (var valᴛ14, nint valᴛ16, nint valᴛ18) = (b.Clone(), 6, 9);
    valᴛ13.Assign(valᴛ14);
    valᴛ15 = valᴛ16;
    valᴛ17 = valᴛ18;
    show("inside", n, s.OrTypedNil(2L));

    var m = new map<nint, nint>{};
    var evalᴛ9 = mark("s", s);
    var evalᴛ10 = mark<nint>("j", 0);
    var evalᴛ11 = mark("m", m);
    var evalᴛ12 = mark<nint>("i", 1);
    ref var valᴛ19 = ref evalᴛ9[evalᴛ10];
    ref var valᴛ21 = ref mark("t", s)[mark<nint>("k", 1)];
    (var valᴛ20, evalᴛ11[evalᴛ12], var valᴛ22) = (a.Clone(), 7, b.Clone());
    valᴛ19.Assign(valᴛ20);
    valᴛ21.Assign(valᴛ22);
    show("a map element between", m, s.OrTypedNil(2L));
}

internal static void words() {
    var n = new slice<nint>(2);
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 5;
    ref var u = ref heap<@unsafe.Pointer>(out var Ꮡu);
    var p = Ꮡu;
    var evalᴛ1 = mark("n", n);
    var evalᴛ2 = mark<nint>("i", 1);
    var valᴛ1 = mark("p", p);
    (evalᴛ1[evalᴛ2], @unsafe.Pointer valᴛ2) = (mark<nint>("v", 1), mark("w", @unsafe.Pointer.FromPinnedBox(Ꮡx)));
    @unsafe.Pointer.StoreWord(valᴛ1, valᴛ2);
    show("word", n, ~@unsafe.Pointer.To<nint>(u));
}

} // end main_package

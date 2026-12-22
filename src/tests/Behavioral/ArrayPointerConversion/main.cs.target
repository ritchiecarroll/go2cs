namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using weak = weak_package;

partial class main_package {

partial struct arr /*[3]nint*/;
partial struct sib /*[3]nint*/;
partial struct chain /*arr*/;
partial struct names /*[2]@string*/;
partial struct pair /*[2]nint*/;
partial struct grid /*[2]arr*/;

partial struct holder {
    internal @string tag;
    internal arr s;
    internal array<nint> raw = new(3);
}

partial struct wrap {
    internal /*[3]*/ ж<array<nint>> p;
    internal ж<sib> q;
}

internal static nint sum(this ref arr a) { return a.Value[0] + a.Value[1] + a.Value[2]; }

internal static void scale(ref array<nint> dst, ref array<nint> src, nint by) {
    foreach (var i in range(/* dst */ 3)) {
        dst[i] = src[i] * by;
    }
}

internal static void bump(ref arr p) { p[0]++; }

internal static bool isNil(/*[3]*/ ж<array<nint>> p) { return p == nil; }

internal static /*[3]*/ ж<array<nint>> keep(ж<arr> p) { return p.Reinterpret<arr, array<nint>>(); }

internal static /*[3]*/ ж<array<E>> view<E>(/*[3]*/ ж<array<E>> p) { return p; }

internal static void lifetime() {
    var x = @new<arr>();
    x.Value[1] = 5;
    var c = x.Reinterpret<arr, array<nint>>();
    fmt.Println("printed", fmt.Sprintf("%p"u8, c.OrTypedNil(3L)) == fmt.Sprintf("%p"u8, x.OrTypedNil(3L)), fmt.Sprintf("%p"u8, c.OrTypedNil(3L)) == fmt.Sprintf("%v"u8, @unsafe.Pointer.FromPinnedBox(x)),
        (~c).Clone(), c.Reinterpret<array<nint>, arr>() == x);

    var ran = new channel<@string>(4);
    var ranʗ1 = ran;
    runtime.SetFinalizer(c.OrTypedNil(3L), [GoFunc("lifetime.func1")] ([GoArrayDims(3)] ж<array<nint>> q) => {
        var evalᴛ1 = fmt.Sprint("finalizer ", q.Value);
        ranʗ1.ᐸꟷ(evalᴛ1);
    });
    var ranʗ2 = ran;
    runtime.AddCleanup(x.Reinterpret<arr, sib>(), [GoFunc("lifetime.func2")] (nint n) => {
        var evalᴛ2 = fmt.Sprint("cleanup ", n);
        ranʗ2.ᐸꟷ(evalᴛ2);
    }, 7);
    var (w, again) = (weak.Make<array<nint>>(c), weak.Make<array<nint>>(x.Reinterpret<arr, array<nint>>()));
    c = ж<array<nint>>.NilBoxOfDims(3L);
    foreach (var _ᴛ1 in range(3)) {
        runtime.GC();
    }
    var ranᴛ1 = ran;
    switch (builtin.trySelect(ᐸꟷ(ranᴛ1, ꓸꓸꓸ))) {
    case 0 when ranᴛ1.ꟷᐳ(out var r): {
        fmt.Println("early", r);
        break;
    }
    default: {
        fmt.Println("held", w.Value() == x.Reinterpret<arr, array<nint>>(), w == again);
        break;
    }}
    runtime.KeepAlive(x.OrTypedNil(3L));
    runtime.SetFinalizer(x.OrTypedNil(3L), default);
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var b = ref heap<arr>(new arr(new nint[]{4, 5, 6}.array()), out var Ꮡb);
    var p = Ꮡb.Reinterpret<arr, array<nint>>();

    fmt.Println("same", p == Ꮡb.Reinterpret<arr, array<nint>>(), Ꮡb.Reinterpret<arr, sib>() == Ꮡb.Reinterpret<arr, sib>(), p.Reinterpret<array<nint>, sib>() == Ꮡb.Reinterpret<arr, sib>());
    fmt.Println("back", p.Reinterpret<array<nint>, arr>() == Ꮡb, (p.Reinterpret<array<nint>, sib>()).Reinterpret<sib, arr>() == Ꮡb, (p.Reinterpret<array<nint>, arr>()).sum());
    fmt.Println("chain", Ꮡb.Reinterpret<arr, chain>() == Ꮡb.Reinterpret<arr, chain>(), (Ꮡb.Reinterpret<arr, chain>()).Reinterpret<chain, arr>() == Ꮡb, (Ꮡb.Reinterpret<arr, chain>()).Reinterpret<chain, array<nint>>() == p);
    ref var other = ref heap<arr>(b.Clone(), out var Ꮡother);
    fmt.Println("other", p == Ꮡother.Reinterpret<arr, array<nint>>(), Ꮡb.Reinterpret<arr, sib>() == Ꮡother.Reinterpret<arr, sib>());
    var m = GoReflect.WithMapKeyDims(new map<ж<array<nint>>, @string>{[p] = "b"}, 3);
    var evalᴛ1 = keep(Ꮡb);
    fmt.Println("key", m[Ꮡb.Reinterpret<arr, array<nint>>()], m[evalᴛ1], len(m[Ꮡother.Reinterpret<arr, array<nint>>()]));
    fmt.Println("element", (Ꮡb.Reinterpret<arr, array<nint>>()).at<nint>(1) == Ꮡb.at<nint>(1), p.at<nint>(2) == Ꮡb.at<nint>(2));
    fmt.Println("number", @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(Ꮡb), (uintptr)p == (uintptr)Ꮡb);

    ж<arr> np = ж<arr>.NilBoxOfDims(3L);
    ж<array<nint>> nu = ж<array<nint>>.NilBoxOfDims(3L);
    fmt.Println("nil", np.Reinterpret<arr, array<nint>>() == nil, np.Reinterpret<arr, sib>() == nil, nu.Reinterpret<array<nint>, arr>() == nil, isNil(np.Reinterpret<arr, array<nint>>()), /* len((*[3]int)(np)) */ (nint)3);

    p.Value[0] = 40;
    b[1] = 50;
    (Ꮡb.Reinterpret<arr, sib>()).Value[2] = 60;
    fmt.Println("write", b, p.Value, ~p.Reinterpret<array<nint>, sib>());
    p.Assign(array<nint>([7, 8, 9]));
    fmt.Println("whole", b);
    var (older, cut) = (Ꮡb.Reinterpret<arr, sib>(), Ꮡb.Reinterpret<arr, array<nint>>().slice(1));
    var v3 = array<nint>([70, 80, 90]);
    (Ꮡb.Reinterpret<arr, array<nint>>()).Assign(v3);
    v3[0] = 0;
    fmt.Println("whole again", b, older.Value, p.Value, cut);
    b.Assign(new arr(new nint[]{1, 2, 3}.array()));
    fmt.Println("assigned", p.Value, p.slice(0, 2));
    ref var valᴛ1 = ref (Ꮡb.Reinterpret<arr, sib>()).Value;
    (var valᴛ2, var otherᴛ1) = (new sib(new nint[]{5, 5, 5}.array()), new arr(new nint[]{6, 6, 6}.array()));
    valᴛ1.Assign(valᴛ2);
    other.Assign(otherᴛ1);
    fmt.Println("tuple", b, other);

    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡa);
    var ᴛ1 = (arr)(a);
    bump(ref ᴛ1);
    var d = Ꮡa.Reinterpret<array<nint>, arr>();
    d.Value[2] = 30;
    (Ꮡa.Reinterpret<array<nint>, arr>()).Value.Assign(new arr(new nint[]{a[2], a[1], a[0]}.array()));
    var evalᴛ2 = d.sum();
    fmt.Println("unnamed", a.Clone(), evalᴛ2, d == Ꮡa.Reinterpret<array<nint>, arr>(), Ꮡa.Reinterpret<array<nint>, arr>() == d);

    ref var h = ref heap<holder>(new holder(tag: "h"), out var Ꮡh);
    Ꮡh.reset();
    (Ꮡh.Ꮡraw.Reinterpret<array<nint>, arr>()).Value[1] = 2;
    fmt.Println("field", h, Ꮡh.Ꮡs.Reinterpret<arr, array<nint>>() == Ꮡh.Ꮡs.Reinterpret<arr, array<nint>>(), Ꮡh.Ꮡraw.Reinterpret<array<nint>, arr>() == Ꮡh.Ꮡraw.Reinterpret<array<nint>, arr>());
    fmt.Println("field number", @unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡs.Reinterpret<arr, array<nint>>()) == @unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡs), @unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡraw.Reinterpret<array<nint>, arr>()) == @unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡraw));
    var rows = GoReflect.WithElemDims(new slice<arr>(2), 3);
    (Ꮡ(rows, 1).Reinterpret<arr, array<nint>>()).Value[0] = 1;
    rows[0].Assign(new arr(new nint[]{9, 9, 9}.array()));
    fmt.Println("row", rows, Ꮡ(rows, 1).Reinterpret<arr, array<nint>>() == Ꮡ(rows, 1).Reinterpret<arr, array<nint>>(), Ꮡ(rows, 0).Reinterpret<arr, array<nint>>() == Ꮡ(rows, 1).Reinterpret<arr, array<nint>>());
    ref var g = ref heap(new grid(), out var Ꮡg);
    (Ꮡg.Reinterpret<grid, array<arr>>()).Value[1][2] = 7;
    (Ꮡg.at<arr>(0).Reinterpret<arr, array<nint>>()).Value[0] = 8;
    fmt.Println("grid", g);
    ref var n = ref heap(new names(), out var Ꮡn);
    (Ꮡn.Reinterpret<names, array<@string>>()).Value[1] = "x";
    fmt.Printf("%q %v\n"u8, n, Ꮡn.Reinterpret<names, array<@string>>() == Ꮡn.Reinterpret<names, array<@string>>());
    var fresh = @new<arr>();
    (fresh.Reinterpret<arr, array<nint>>()).Value[1] = 1;
    fmt.Println("fresh", fresh.Value);

    var held = weak.Make<array<nint>>(fresh.Reinterpret<arr, array<nint>>());
    runtime.GC();
    runtime.GC();
    fmt.Println("weak", held.Value() != nil, held.Value() == fresh.Reinterpret<arr, array<nint>>());
    runtime.KeepAlive(fresh.OrTypedNil(3L));

    lifetime();

    ref var dst = ref heap(new arr(), out var Ꮡdst);
    var src = new sib(new nint[]{1, 2, 3}.array());
    var ᴛ2 = dst.Value;

    var ᴛ3 = src.Value;
    scale(ref ᴛ2, ref ᴛ3, 10);
    var evalᴛ3 = isNil(Ꮡdst.Reinterpret<arr, array<nint>>());
    var evalᴛ4 = keep(Ꮡdst);
    fmt.Println("passed", dst.Clone(), evalᴛ3, evalᴛ4 == Ꮡdst.Reinterpret<arr, array<nint>>());
    var w = new wrap(p: Ꮡdst.Reinterpret<arr, array<nint>>(), q: Ꮡdst.Reinterpret<arr, sib>());
    (w.p.Value[0], w.q.Value[1]) = (11, 22);
    fmt.Println("literal", dst, w == new wrap(Ꮡdst.Reinterpret<arr, array<nint>>(), Ꮡdst.Reinterpret<arr, sib>()));
    any i = Ꮡdst.Reinterpret<arr, array<nint>>();
    var (back, ok) = i._<ж<array<nint>>>(ᐧ, 3);
    var (_, isArr) = i._<ж<arr>>(ᐧ);
    fmt.Println("interface", ok, isArr, back == w.p, AreEqual(i, ((any)Ꮡdst.Reinterpret<arr, array<nint>>())));
    fmt.Printf("%T %T %T %v\n"u8, p.OrTypedNil(3L), p.Reinterpret<array<nint>, sib>().OrTypedNil(3L), d.OrTypedNil(3L), p.OrTypedNil(3L));
    fmt.Println("generic", view(Ꮡdst.Reinterpret<arr, array<nint>>()) == w.p);

    var run = slice<nint>([1, 2, 3, 4]);
    var (two, three) = ((any)Ꮡ(array<nint>.Alias(run, 2)).OrTypedNil(2L), (any)Ꮡ(array<nint>.Alias(run, 3)).OrTypedNil(3L));
    var (ctwo, cthree) = (((any)(Ꮡ((pair)array<nint>.Alias(run, 2))).Reinterpret<pair, array<nint>>().OrTypedNil(2L)), ((any)(Ꮡ((arr)array<nint>.Alias(run, 3))).Reinterpret<arr, array<nint>>().OrTypedNil(3L)));
    fmt.Println("lengths", AreEqual(two, three), AreEqual(ctwo, cthree), AreEqual(two, cthree), AreEqual(ctwo, three));
    var kinds = new map<any, nint>{[two] = 2, [three] = 3};
    kinds[cthree]++;
    fmt.Println("length keys", kinds[two], kinds[((any)Ꮡ(array<nint>.Alias(run, 4)).OrTypedNil(4L))]);
    var conv2 = new map<any, @string>{[ctwo] = "two", [cthree] = "three"};
    fmt.Println("converted length keys", len(conv2), conv2[ctwo], conv2[cthree]);

    var v = reflect.ValueOf(Ꮡdst.Reinterpret<arr, array<nint>>());
    v.Elem().Index(2).SetInt(33);
    var evalᴛ5 = v.Type();
    var evalᴛ6 = v.Elem();
    var evalᴛ7 = evalᴛ6.Len();
    var evalᴛ8 = v.Pointer();
    var evalᴛ9 = reflect.ValueOf(Ꮡdst);
    var evalᴛ10 = evalᴛ9.Pointer();
    fmt.Println("reflect", dst.Clone(), evalᴛ5, evalᴛ7, evalᴛ8 == evalᴛ10);
    v.Elem().Set(reflect.ValueOf(array<nint>([4, 4, 4])));
    var evalᴛ11 = reflect.ValueOf(Ꮡdst);
    var evalᴛ12 = v.Type();
    var evalᴛ13 = evalᴛ11.Convert(evalᴛ12);
    var evalᴛ14 = evalᴛ13.Interface();
    fmt.Println("set", dst.Clone(), AreEqual(evalᴛ14, i));
    reflect.ValueOf(Ꮡdst).Convert(v.Type()).Elem().Set(reflect.ValueOf(array<nint>([5, 6, 7])));
    var evalᴛ15 = v.Elem();
    var evalᴛ16 = evalᴛ15.Interface();
    fmt.Println("convert set", dst.Clone(), w.p.Value.Clone(), w.q.Value.Clone(), evalᴛ16);
    var conv = v.Convert(reflect.TypeOf(ж<chain>.NilBoxOfDims(3L))).Interface()._<ж<chain>>();
    conv.Value[2] = 6;
    var evalᴛ17 = conv == Ꮡdst.Reinterpret<arr, chain>();
    var evalᴛ18 = reflect.TypeOf(Ꮡdst);
    var evalᴛ19 = v.Convert(evalᴛ18);
    var evalᴛ20 = evalᴛ19.Interface();
    fmt.Println("convert", dst.Clone(), evalᴛ17, AreEqual(evalᴛ20, ((any)(Ꮡdst))));
    fmt.Println("nil type", reflect.TypeOf(np.Reinterpret<arr, array<nint>>().OrTypedNil(3L)), reflect.TypeOf(np.Reinterpret<arr, array<nint>>().OrTypedNil(3L)).Elem().Len(), reflect.ValueOf(np.Reinterpret<arr, sib>().OrTypedNil(3L)).IsNil());

    nint total = 0;
    foreach (var (_, x) in range((Ꮡdst.Reinterpret<arr, array<nint>>()).Value)) {
        total += x;
    }
    var s = Ꮡdst.Reinterpret<arr, array<nint>>().slice(1);
    s[0] = 1;
    fmt.Println("ranged", total, dst, /* len((*[3]int)(&dst)) */ (nint)3, cap(s));
    [GoFunc("main.func1")] ж<sib> f() => Ꮡdst.Reinterpret<arr, sib>();
    f().Value[0] = 100;
    defer([GoFunc("main.func2")] ([GoArrayDims(3)] ж<array<nint>> q) => {
        fmt.Println("deferred", q.Value.Clone(), recover() != nil);
    }, Ꮡdst.Reinterpret<arr, array<nint>>(), ref ᒐ);
    fmt.Println((np.Reinterpret<arr, array<nint>>()).Value[0]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct S {
    public nint N;
    public array<nint> A = new(2);
}

public static nint Show(this S s) {
    s = s.ΔClone();

    return s.A[0];
}

partial struct S2 {
    public nint N;
    public array<nint> A = new(2);
}

partial struct Arr /*[2]nint*/;

public static nint Show(this Arr a) {
    a = a.Clone();

    return a[0];
}

/*[2][2]*/ partial struct Grid /*[2]array<nint>*/;

partial struct Outer {
    /*embed*/ public S S;
    public Grid G;
    public /*[2]*/ ж<array<nint>> P;
}

partial interface Shower {
    nint Show();
}

partial struct Box<T> {
    public array<T> V = new(2);
}

internal partial struct main_ints /*[]nint*/;

internal static void main() {
    var (anyT, showT) = (reflect.TypeFor<any>(), reflect.TypeFor<Shower>());
    ref var x = ref heap<array<nint>>(out var Ꮡx);
    x = array<nint>([1, 2]);
    ref var s = ref heap<S>(out var Ꮡs);
    s = new S(1, array<nint>([2, 3]));
    ref var g = ref heap<Grid>(out var Ꮡg);
    g = new Grid(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array());
    ref var o = ref heap<Outer>(new Outer(s.ΔClone(), g.Clone(), Ꮡx), out var Ꮡo);
    ref var b = ref heap<Box<nint>>(new Box<nint>(array<nint>([1, 2])), out var Ꮡb);
    ref var a = ref heap<Arr>(new Arr(new nint[]{1, 2}.array()), out var Ꮡa);
    var (vx, vs, vg, vo, vb, va) = (reflect.ValueOf(Ꮡx).Elem(), reflect.ValueOf(Ꮡs).Elem(), reflect.ValueOf(Ꮡg).Elem(), reflect.ValueOf(Ꮡo).Elem(), reflect.ValueOf(Ꮡb).Elem(), reflect.ValueOf(Ꮡa).Elem());
    var @out = slice<reflect.Value>([
        vx.Convert(anyT), vs.Convert(anyT), vg.Convert(anyT), vo.Convert(anyT), vb.Convert(anyT), va.Convert(anyT),
        vs.Convert(showT), va.Convert(showT), vo.Convert(showT),
        vx.Convert(reflect.TypeFor<Arr>()), va.Convert(reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(2L)).Elem()), vs.Convert(reflect.TypeFor<S2>()),
        vg.Convert(reflect.TypeOf(ж<array<array<nint>>>.NilBoxOfDims(2L, 2L)).Elem()), vx.Convert(vx.Type()), vs.Convert(vs.Type()), vo.Convert(vo.Type()),
        vs.Field(1).Convert(anyT), vs.Field(1).Convert(reflect.TypeFor<Arr>()), vo.Field(1).Index(1).Convert(anyT),
        vo.Field(0).Convert(showT), vo.Field(2).Elem().Convert(anyT)
    ]);
    (x[0], s.A[0], g[1][0], b.V[0], a[0]) = (100, 200, 300, 400, 500);
    (o.A[0], o.G[1][0]) = (600, 700);
    foreach (var (iΔ1, v) in range(@out)) {
        if (AreEqual(v.Type(), reflect.TypeFor<any>()) && AreEqual(v.Elem().Type(), reflect.TypeFor<Outer>()) || AreEqual(v.Type(), reflect.TypeFor<Shower>()) && AreEqual(v.Elem().Type(), reflect.TypeFor<Outer>())) {
            var cΔ1 = v.Interface()._<Outer>();
            fmt.Println(iΔ1, v.CanAddr(), cΔ1.S.ΔClone(), cΔ1.G.Clone(), cΔ1.P == Ꮡx);
            continue;
        }
        if (AreEqual(v.Type(), reflect.TypeFor<Outer>())) {
            fmt.Println(iΔ1, v.CanAddr(), v.Field(0), v.Field(1));
            continue;
        }
        fmt.Println(iΔ1, v.CanAddr(), v.Type(), v);
    }

    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var e = reflect.ValueOf(rows.OrTypedNil(2L)).Index(1);
    var (c, d) = (e.Convert(anyT), e.Convert(reflect.TypeFor<Arr>()));
    e.Index(0).SetInt(30);
    var m = reflect.ValueOf(GoReflect.WithMapElemDims(new map<@string, array<nint>>{["k"] = array<nint>([5, 6])}, 2)).MapIndex(reflect.ValueOf("k")).Convert(reflect.TypeFor<Arr>());
    ref var i = ref heap<any>(out var Ꮡi);

    i = array<nint>([7, 8]);
    var n = reflect.ValueOf(Ꮡi).Elem().Convert(anyT);
    i = (nint)9;
    fmt.Println(c, d, rows.OrTypedNil(2L), m, n);

    var p = reflect.ValueOf(array<nint>([1, 2]));
    var q = p.Convert(reflect.TypeFor<Arr>());
    var r = q.Interface()._<Arr>();
    r[0] = 10;
    var t = reflect.New(q.Type()).Elem();
    t.Set(q);
    t.Index(1).SetInt(20);
    fmt.Println(p, q, r.Clone(), t);

    ref var sl = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡsl);
    var u = reflect.ValueOf(Ꮡsl).Elem().Convert(reflect.TypeFor<main_ints>());
    var w = reflect.ValueOf(Ꮡsl).Elem().Convert(reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(2L)).Elem());
    var z = reflect.ValueOf(Ꮡsl).Elem().Convert(reflect.TypeOf(ж<ж<array<nint>>>.NilBoxOfDims(2L)).Elem());
    sl[0] = 11;
    fmt.Println(u, w, z.Elem());
}

} // end main_package

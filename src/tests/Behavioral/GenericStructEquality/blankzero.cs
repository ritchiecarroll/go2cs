namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct words /*[2]uint16*/;

partial struct pad {
    internal nint a;
    internal array<nint> _ = new(2);
}

partial struct grid {
    internal nint a;
    internal array<array<byte>> _ = new(2, () => new(3));
    internal array<Action> __ = new(0);
    internal words ___;
    internal array<ж<nint>> ____ = new(2);
}

partial struct overStruct {
    internal nint a;
    internal sized _;
    internal array<sized> __ = new(2, () => new());
}

partial struct padHolder {
    internal pad p;
    internal slice<pad> list;
}

partial struct padEmbed {
    /*embed*/ internal pad pad;
    internal nint n;
}

partial struct padOf<T> {
    internal T v;
    internal array<nint> _ = new(2);
    internal sized __;
}

internal static pad /*p*/ namedPad() {
    pad p = default;

    return p;
}

internal static T /*z*/ zeroOf<T>() {
    T z = builtin.GoZero<T>();

    return z;
}

internal partial struct blankZeros_anon /*dyn*/ {
    internal nint n;
    internal array<bool> _ = new(2);
}

internal static void blankZeros() {
    ref var p = ref heap(new pad(), out var Ꮡp);
    var evalᴛ1 = new pad();
    var evalᴛ2 = namedPad();
    var evalᴛ3 = zeroOf<pad>();
    fmt.Println(p, Ꮡp, evalᴛ1, @new<pad>().Value, evalᴛ2, evalᴛ3);
    fmt.Printf("%v %+v %#v\n"u8, p, p, p);

    ref var g = ref heap(new grid(), out var Ꮡg);
    fmt.Printf("%v %+v\n"u8, g, Ꮡg);

    ref var o = ref heap(new overStruct(), out var Ꮡo);
    fmt.Printf("%v %+v\n"u8, o, Ꮡo);

    ref var h = ref heap(new padHolder(), out var Ꮡh);
    h.list = new slice<pad>(1, 3);
    h.list = append(h.list[..1], new pad(a: 4));
    fmt.Printf("%v %+v\n"u8, h, Ꮡh);

    padEmbed e = new(nil);
    array<pad> pads = new(2);
    fmt.Println(e, pads, new map<@string, pad>{["a"] = new(a: 1)}["b"], new map<@string, pad>{["a"] = p});

    padOf<@string> of = default;
    fmt.Printf("%v %+v\n"u8, of, zeroOf<padOf<pad>>());

    var anon = new blankZeros_anon(n: 3);
    blankZeros_anon anonZero = default;
    fmt.Println(anon, anonZero);

    fmt.Println(reflect.DeepEqual(p, new pad()), reflect.DeepEqual(Ꮡp, @new<pad>()), reflect.DeepEqual(o, new overStruct()), reflect.DeepEqual(p, new pad(a: 1)));
    fmt.Println(reflect.DeepEqual(h, new padHolder(list: [new(), new(a: 4)])), p == new pad(), AreEqual(((any)p), ((any)new pad())));

    ref var q = ref heap(new pad(), out var Ꮡq);
    pad r = default;
    var f = reflect.ValueOf(Ꮡq).Elem().Field(1);
    fmt.Println(f.Len(), f.Index(1).Int(), f.CanAddr(), f.CanSet(), f.IsZero(), reflect.ValueOf(r).Field(1).Len(), reflect.ValueOf(q).IsZero());
    fmt.Println(reflect.New(reflect.TypeOf(o)).Elem(), reflect.Zero(reflect.TypeOf(p)));

    var c = q;
    q.a = 9;
    fmt.Println(q, c, q == c, len(new map<pad, nint>{[q] = 1, [c] = 2, [r] = 3}));
}

} // end main_package

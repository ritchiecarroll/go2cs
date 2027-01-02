namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct inner {
    internal @string a;
}

partial struct Q {
    public nint A;
    internal nint b;
    internal int32 c;
}

partial struct holder {
    internal ж<Q> p;
}

partial interface named {
    @string Name();
}

public static @string Name(this ж<Q> Ꮡq) {
    if (Ꮡq == nil) {
        return "nil Q";
    }
    return "a Q";
}

partial struct P {
    public nint Public;
    internal nint @private;
    internal inner s;
    internal ж<nint> ptr;
}

internal static partial reflect.Value field(reflect.Value v, nint i) {
    var f = v.Type().Field(i);
    return reflect.NewAt(f.Type, @unsafe.Add((@unsafe.Pointer)v.UnsafeAddr(), f.Offset)).Elem();
}

internal static partial void main() {
    ref var n = ref heap<nint>(7, out var Ꮡn);
    ref var x = ref heap<P>(new P(1, 2, new inner("x"), Ꮡn), out var Ꮡx);
    var v = reflect.ValueOf(Ꮡx).Elem();

    for (nint i = 0; i < v.NumField(); i++) {
        var ve = field(v, i);
        fmt.Println(v.Type().Field(i).Name, ve.Kind(), ve.CanSet());
    }

    fmt.Println(field(v, 0).Interface(), field(v, 1).Interface(), field(v, 2).Interface(), field(v, 3).Interface()._<ж<nint>>().Value);

    field(v, 1).SetInt(20);
    field(v, 2).Set(reflect.ValueOf(new inner("z")));
    fmt.Println(x.@private, x.s.a);

    ref var y = ref heap<P>(new P(1, 3, new inner("y"), Ꮡn), out var Ꮡy);
    var w = reflect.ValueOf(Ꮡy).Elem();
    fmt.Println(AreEqual(field(v, 1).Interface(), field(w, 1).Interface()));
    fmt.Println(reflect.DeepEqual(field(v, 2).Interface(), field(w, 2).Interface()));

    ref var q = ref heap<Q>(new Q(4, 5, 6), out var Ꮡq);
    var u = reflect.ValueOf(Ꮡq).Elem();
    fmt.Println(field(u, 0).Interface(), field(u, 1).Interface(), field(u, 2).Interface());
    field(u, 1).SetInt(50);
    fmt.Println(q.b);

    var p = reflect.NewAt(reflect.TypeOf((nint)0), @unsafe.Pointer.FromPinnedBox(Ꮡn));
    p.Elem().SetInt(9);
    fmt.Println(n);

    var none = reflect.NewAt(reflect.TypeOf(q), nil);
    var (typed, ok) = none.Interface()._<ж<Q>>(ᐧ);
    fmt.Println(none.IsNil(), none.Type(), typed == nil, ok);
    fmt.Println(reflect.NewAt(reflect.TypeOf(new nint[]{}.array(2)), nil).Type(), reflect.NewAt(reflect.TypeOf(Ꮡq), nil).IsNil());

    holder h = default;
    named m = new Qжnamed(((ж<Q>)nil));
    slice<byte> data = default;
    foreach (var (_, nilQ) in range(slice<@unsafe.Pointer>([
        @unsafe.Pointer.FromPinnedBox((ж<Q>)nil),
        @unsafe.Pointer.FromPinnedBox(h.p),
        @unsafe.Pointer.FromPinnedBox(m._<named, ж<Q>>()),
        @unsafe.Pointer.FromPinnedBox(reflect.Zero(reflect.TypeOf(Ꮡq)).Interface()._<ж<Q>>())
    ]))) {
        var at = reflect.NewAt(reflect.TypeOf(q), nilQ);
        fmt.Println(at.IsNil(), at.Interface()._<ж<Q>>() == nil, at.Interface()._<named>().Name());
    }
    fmt.Println(reflect.NewAt(reflect.TypeOf((byte)0), @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(data))).IsNil());
}

} // end main_package

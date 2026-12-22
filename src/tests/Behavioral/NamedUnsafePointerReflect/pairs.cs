namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct count /*num:nint*/;

partial struct point {
    public nint X, Y;
}

partial struct vector {
    public nint A, B;
}

partial struct pair {
    public @string Name;
    public nint N;
}

partial struct label {
    public @string Text;
    public nint Count;
}

public partial struct intPtr /*ж<nint>*/;

partial struct slot {
    public nint N;
    public intPtr T;
    public wrapped U;
}

public partial struct wrapped /*global::go.unsafe_package.Pointer*/;

internal static reflect.Value newAt(any zero, @unsafe.Pointer p) {
    return reflect.NewAt(reflect.TypeOf(zero), p).Elem();
}

internal static void runTimePairs() {
    ref var n = ref heap<nint>(out var Ꮡn);
    n = 7;
    ref var m = ref heap<nint>(out var Ꮡm);
    m = 8;

    var c = newAt((count)0, @unsafe.Pointer.FromPinnedBox(Ꮡn));
    fmt.Println("count over an int:", c.Int(), c.Type());
    c.SetInt(70);
    fmt.Println("written:", n);

    ref var f = ref heap<float64>(1.5D, out var Ꮡf);
    var bits = newAt((uint64)0, @unsafe.Pointer.FromPinnedBox(Ꮡf));
    bits.SetUint(bits.Uint() + ((uint64)1 << 52));
    fmt.Println("bits of a float64:", f);

    ref var p = ref heap<point>(new point(1, 2), out var Ꮡp);
    var v = newAt(new vector(), @unsafe.Pointer.FromPinnedBox(Ꮡp));
    v.Field(1).SetInt(20);
    fmt.Println("vector over a point:", v.Interface(), p);

    ref var q = ref heap<pair>(new pair("a", 1), out var Ꮡq);
    var l = newAt(new label(), @unsafe.Pointer.FromPinnedBox(Ꮡq));
    l.Field(0).SetString("b");
    fmt.Println("label over a pair:", l.Interface(), q);

    var s = slice<nint>([1, 2, 3]);
    newAt((count)0, @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1))).SetInt(22);
    fmt.Println("count over an element:", s);

    ref var raw = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡn), out var Ꮡraw);
    var w = newAt((wrapped)default, @unsafe.Pointer.FromBox(Ꮡraw));
    fmt.Println("a defined unsafe.Pointer over a plain one:", ~@unsafe.Pointer.To<nint>(w.UnsafePointer()));
    w.SetPointer(@unsafe.Pointer.FromPinnedBox(Ꮡm));
    fmt.Println("written:", ~@unsafe.Pointer.To<nint>(raw));

    ref var h = ref heap<slot>(new slot(T: Ꮡn), out var Ꮡh);
    var inside = @unsafe.Pointer.To<ж<nint>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡh), /* unsafe.Offsetof(h.T) */ (uintptr)8));
    fmt.Println("a defined pointer in a field:", (inside.ValueSlot).Value);
    global::go.golib.HeaderStore.StoreSlot(inside, Ꮡm);
    fmt.Println("written:", h.T.Value);

    var k = reflect.ValueOf(Ꮡn).Convert(reflect.TypeOf((ж<count>)nil));
    k.Elem().SetInt(71);
    var evalᴛ1 = k.Type();
    var evalᴛ2 = k.UnsafePointer();
    fmt.Println("converted:", n, evalᴛ1, evalᴛ2 == @unsafe.Pointer.FromPinnedBox(Ꮡn));

    var r = reflect.ValueOf(Ꮡ(new vector(3, 4))).Convert(reflect.TypeOf((ж<named>)nil));
    r.Elem().Field(0).SetInt(30);
    fmt.Println("converted struct pointer:", r.Elem().Interface(), r.Type());

    var d = reflect.ValueOf(Ꮡn).Convert(reflect.TypeOf((intPtr)nil));
    fmt.Println("converted to a defined pointer:", d.Type(), d.Elem().Int());
}

partial struct named /*vector*/;

} // end main_package

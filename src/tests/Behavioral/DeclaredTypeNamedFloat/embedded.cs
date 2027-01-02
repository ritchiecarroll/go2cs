namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct real {
    /*embed*/ internal @float @float;
    internal int64 n;
}

partial struct realPtr {
    /*embed*/ internal ж<@float> @float;
}

partial struct Δuint /*num:float64*/;

internal static @string Half(this Δuint u) { return fmt.Sprint("half ", (float64)u / 2D); }

partial interface halver {
    @string Half();
}

partial struct counted {
    /*embed*/ internal Δuint @uint;
    internal int64 n;
}

partial struct countedPtr {
    /*embed*/ internal ж<Δuint> @uint;
}

internal static partial void embedded() {
    ref var r = ref heap<real>(new real(new @float(1, 2), 3), out var Ꮡr);
    fmt.Printf("%T %v\n"u8, r.@float, r);
    fmt.Println(reflect.TypeOf(r).Field(0).Type, reflect.TypeOf(new realPtr()).Field(0).Type);

    fmt.Stringer s = r.@float;
    fmt.Println(s, r.String(), new realPtr(Ꮡr.Ꮡfloat).String());
    Ꮡr.of(real.Ꮡfloat).normalize();
    fmt.Println(r.fracBits);

    ref var c = ref heap<counted>(new counted(1.5D, 1), out var Ꮡc);
    c.@uint = 7D;
    fmt.Printf("%T %v\n"u8, c.@uint, c);
    fmt.Println(reflect.TypeOf(c).Field(0).Type, reflect.TypeOf(new countedPtr()).Field(0).Type);

    var (_, ok) = ((any)c.@uint)._<Δuint>(ᐧ);
    halver h = c.@uint;
    fmt.Println(ok, h.Half(), ((halver)c).Half(), ((halver)new countedPtr(Ꮡc.Ꮡuint)).Half());

    switch (((any)c.@uint).type()) {
    case float64 v: {
        fmt.Println("float64", v);
        break;
    }
    case Δuint v: {
        fmt.Println("uint", v);
        break;
    }}
}

internal partial struct embeddedLocal_float /*num:float64*/;

internal partial struct embeddedLocal_real /*dyn*/ {
    /*embed*/ internal embeddedLocal_float @float;
    internal int64 n;
}

internal static partial void embeddedLocal() {
    var r = new embeddedLocal_real(1.5D, 1);
    r.@float += 2D;
    var (_, ok) = ((any)r.@float)._<embeddedLocal_float>(ᐧ);
    fmt.Printf("%T %v %v\n"u8, r.@float, r, ok);
    fmt.Println(reflect.TypeOf(r).Field(0).Type);
}

} // end main_package

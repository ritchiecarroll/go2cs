namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using time = time_package;
using stclib = StructTypeParamConversion.stclib_package;
using StructTypeParamConversion;
using encoding;

partial class main_package {

partial interface times<ΔT> {
    //  Type constraints: stclib.PlainDate | stclib.Seconds
    // Derived operators: none
}

internal static void put<T>(map<@string, any> m, @string k, ref time.Time t)
    where T : /* times = stclib.PlainDate | stclib.Seconds */ new()
{
    ref var n = ref heap<T>(builtin.structcast<time.Time, T>(t), out var Ꮡn);
    m[k] = Ꮡn;
}

internal static error get<T>(@string data, ref ж<time.Time> t)
    where T : /* times = stclib.PlainDate | stclib.Seconds */ new()
{
    ref var aux = ref heap(builtin.GoZero<T>(), out var Ꮡaux);

    var err = json.Unmarshal(slice<byte>(data), Ꮡaux); if (err != nil) {
        return err;
    }

    ref var n = ref heap<time.Time>(builtin.structcast<T, time.Time>(aux), out var Ꮡn);
    t = Ꮡn;

    return default;
}

partial struct own /*global::go.StructTypeParamConversion.stclib_package.Pt*/;

internal static @string String(this own o) { return fmt.Sprintf("own(%d, %d)"u8, o.X, o.Y); }

partial struct celsius {
    public nint X, Y;
}

partial struct point {
    public nint X, Y;
}

internal static B swap<A, B>(A a)
    where A : /* own | celsius | stclib.Pt */ new()
    where B : /* own | celsius | stclib.Pt */ new()
{
    a = a.ΔCopy();

    var p = builtin.structcast<A, stclib.Pt>(a);
    (p.X, p.Y) = (p.Y, p.X);

    return builtin.structcast<stclib.Pt, B>(p);
}

internal static B direct<A, B>(A a)
    where A : /* own | celsius | stclib.Pt */ new()
    where B : /* own | celsius | stclib.Pt */ new()
{
    a = a.ΔCopy();

    return builtin.structcast<A, B>(a).ΔCopy();
}

internal static T @double<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    var p = builtin.structcast<T, point>(v);

    return builtin.structcast<point, T>(new point(p.X * 2, p.Y * 2));
}

internal partial struct main_v /*dyn*/ {
    public nint X, Y;
}

internal static void main() {
    var d = time.Date(2026, 12, 24, 19, 50, 7, 0, time.UTC);
    var m = new map<@string, any>{};
    put<stclib.PlainDate>(m, "date", ref d);
    put<stclib.Seconds>(m, "seconds", ref d);

    d = d.AddDate(1, 0, 0);
    var (b, err) = json.Marshal(m);
    fmt.Println((@string)b, err);
    fmt.Printf("%T %T\n"u8, m["date"], m["seconds"]);

    ref var t = ref heap<ж<time.Time>>(out var Ꮡt);
    fmt.Println(get<stclib.PlainDate>(@"""2020-02-03""", ref t), t.OrTypedNil());
    fmt.Println(get<stclib.Seconds>(@"""41""", ref t), t.OrTypedNil());
    fmt.Println(get<stclib.Seconds>(@"""x""", ref t) != nil, t.OrTypedNil());

    var p = swap<own, stclib.Pt>(new own(new stclib.Pt(1, 2)));
    fmt.Printf("%T %v\n"u8, p, p);

    var o = swap<stclib.Pt, own>(p);
    fmt.Printf("%T %v\n"u8, o, o);

    var c = direct<own, celsius>(o);
    fmt.Printf("%T %v %T %v\n"u8, c, c, @double(c), @double(o));
    fmt.Printf("%T %v\n"u8, (any)@double(new main_v(3, 4)), @double(new main_v(3, 4)));
}

} // end main_package

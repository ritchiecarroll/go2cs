namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using lib = TypeParamKeywordNames.lib_package;
using TypeParamKeywordNames;
using encoding;

partial class main_package {

partial struct own {
    internal nint @in, @out;
    internal @string @event;
    public @string Object; /*`json:"object"`*/
}

partial struct wrap<Δin> {
    /*embed*/ public ж<TypeParamKeywordNames.lib_package.Stream<Δin, @string>> Stream;
    internal Δin @object;
}

internal static (Δin, slice<@string>) both<Δin>(this wrap<Δin> w, Δin more) {
    w = w.ΔClone();

    var @object = w.@object.ΔCopy();
    var @out = w.Stream.Push(more).All();
    return (@object, @out);
}

partial struct bell {
}

internal static @string Fire(this bell _, @string s) { return "ding "u8 + s; }

internal static void Set(this ref own o, @string s) { o.@event = s; }

internal static @string /*event*/ locals(nint @in, nint @out) {
    @string @event = default;

    ref var @params = ref heap<nint>(@in + @out, out var Ꮡparams);
    var @ref = Ꮡparams;
    @ref.Value++;
    func([GoFunc("locals.func1")] () => {
        @event = fmt.Sprint(Ꮡparams.Value);
    })();
    return @event;
}

internal static Δobject @object<Δobject>(Δobject v) {
    v = v.ΔCopy();

    return v;
}

internal static (when, Δwhere, var_, value) w1<when, Δwhere, var_, value>(when a, Δwhere b, var_ c, value d) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();

    return (a, b, c, d);
}
internal static (dynamic, notnull, unmanaged, allows) w2<dynamic, notnull, unmanaged, allows>(dynamic a, notnull b, unmanaged c, allows d) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();

    return (a, b, c, d);
}
internal static slice<any> w3<Δpartial, async, yield, get, set>(Δpartial a, async b, yield c, get d, set e) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();
    e = e.ΔCopy();

    return [(a).OrTypedNilOf(), (b).OrTypedNilOf(), (c).OrTypedNilOf(), (d).OrTypedNilOf(), (e).OrTypedNilOf()];
}
internal static slice<any> w4<global, init_, managed, nameof, Δawait>(global a, init_ b, managed c, nameof d, Δawait e) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();
    e = e.ΔCopy();

    return [(a).OrTypedNilOf(), (b).OrTypedNilOf(), (c).OrTypedNilOf(), (d).OrTypedNilOf(), (e).OrTypedNilOf()];
}
internal static (slice<Δslice>, map<@string, Δarray>, channel<Δchannel>, heap) w5<Δslice, Δarray, Δchannel, heap>(Δslice a, Δarray b, Δchannel c, heap d) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    d = d.ΔCopy();

    return (slice<Δslice>([a.ΔCopy()]), new map<@string, Δarray>{["b"] = b.ΔCopy()}, new channel<Δchannel>(1), d);
}
internal static slice<any> w6<Δrecord, Δunion, Δrequired, Δscoped, Δfile>(Δrecord a, Δunion b, Δrequired c, Δscoped d, Δfile e) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();
    e = e.ΔCopy();

    return [(a).OrTypedNilOf(), (b).OrTypedNilOf(), (c).OrTypedNilOf(), (d).OrTypedNilOf(), (e).OrTypedNilOf()];
}
internal static slice<any> w7<System, go_, any_, Func, Action>(System a, go_ b, any_ c, Func d, Action e) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();
    e = e.ΔCopy();

    return [(a).OrTypedNilOf(), (b).OrTypedNilOf(), (c).OrTypedNilOf(), (d).OrTypedNilOf(), (e).OrTypedNilOf()];
}
internal static slice<any> w8<field, args, add, remove, and, or, Δnot, with, on, Δfrom>(field a, args b, add c, remove d, and e, or f, Δnot g, with h, on i, Δfrom j) {
    a = a.ΔCopy();
    b = b.ΔCopy();
    c = c.ΔCopy();
    d = d.ΔCopy();
    e = e.ΔCopy();
    f = f.ΔCopy();
    g = g.ΔCopy();
    h = h.ΔCopy();
    i = i.ΔCopy();
    j = j.ΔCopy();

    return [(a).OrTypedNilOf(), (b).OrTypedNilOf(), (c).OrTypedNilOf(), (d).OrTypedNilOf(), (e).OrTypedNilOf(), (f).OrTypedNilOf(), (g).OrTypedNilOf(), (h).OrTypedNilOf(), (i).OrTypedNilOf(), (j).OrTypedNilOf()];
}

internal static (Δint, Δstring) w9<Δint, Δstring>(Δint a, Δstring b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (a, b);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string dongˢ = "dong"u8;

internal static void main() {
    forms();
    containers();

    var s = lib.New([GoFunc("main.func1")] @string (nint i) => fmt.Sprint(i * 2), (nint)1, (nint)2);
    fmt.Println(s.Push(3).All(), s.Last, s.OrTypedNil());
    var w = new wrap<nint>(s, 9);
    var (ᴛ1, ᴛ2) = w.both(4);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.Build<own, lib.SetterΔshapeDyn<ж<own>, own>>("x"), lib.Fire(new bell(), dongˢ), locals(1, 2), @object((@string)"o"));
    var n = new lib.Num<float64>();
    n.Add(1.5D);
    n.Add((float64)2D);
    var o = new own(1, 2, "e", "O");
    var (j, err) = json.Marshal(o);
    fmt.Printf("%v %+v %#v %s %v %T\n"u8, n, o, o, j, err, w);
    var (ᴛ3, ᴛ4, ᴛ5, ᴛ6) = w1<nint, @string, float64, rune>(1, (@string)"b", 2.5D, (rune)'c');
    fmt.Println(ᴛ3, ᴛ4, ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8, ᴛ9, ᴛ10) = w2<nint, @string, float64, rune>(1, (@string)"b", 2.5D, (rune)'c');
    fmt.Println(ᴛ7, ᴛ8, ᴛ9, ᴛ10);
    fmt.Println(w3<nint, nint, nint, nint, nint>(1, 2, 3, 4, 5), w4<nint, nint, nint, nint, nint>(1, 2, 3, 4, 5), w6<nint, nint, nint, nint, nint>(1, 2, 3, 4, 5), w7<nint, nint, nint, nint, nint>(1, 2, 3, 4, 5), w8<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>(1, 2, 3, 4, 5, 6, 7, 8, 9, 0));
    var (a, b, c, d) = w5<nint, nint, nint, nint>((nint)1, (nint)2, (nint)3, 4);
    fmt.Println(a, b, cap(c), d);
    var (ᴛ11, ᴛ12) = w9<@string, nint>((@string)"x", 1);
    fmt.Println(ᴛ11, ᴛ12);
    words();
}

} // end main_package

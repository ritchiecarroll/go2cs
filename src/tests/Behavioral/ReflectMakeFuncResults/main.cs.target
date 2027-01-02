namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct celsius /*num:float64*/;

partial struct pair {
    public nint A;
    public @string B;
}

internal static void mk(any fptr, Func<slice<reflect.Value>, slice<reflect.Value>> results) {
    var fn = reflect.ValueOf(fptr).Elem();
    fn.Set(reflect.MakeFunc(fn.Type(), results));
}

internal static partial void main() {
    ref var @double = ref heap<Func<nint, nint>>(out var Ꮡdouble);
    mk(Ꮡdouble, [GoFunc("main.func1")] (slice<reflect.Value> a) => slice<reflect.Value>([reflect.ValueOf((nint)(a[0].Int() * 2))]));
    fmt.Println("1 one result:", @double(21));

    ref var intSwap = ref heap<Func<nint, nint, (nint, nint)>>(out var ᏑintSwap);
    mk(ᏑintSwap, [GoFunc("main.func2")] (slice<reflect.Value> a) => slice<reflect.Value>([a[1], a[0]]));
    var (x, y) = intSwap(1, 2);
    fmt.Println("2 two results:", x, y);

    ref var split = ref heap<Func<@string, (@string, nint, error)>>(out var Ꮡsplit);
    mk(Ꮡsplit, [GoFunc("main.func3")] (slice<reflect.Value> a) => {
        @string sΔ1 = a[0].String();
        return slice<reflect.Value>([reflect.ValueOf(sΔ1 + "!"), reflect.ValueOf(len(sΔ1)), reflect.ValueOf(errors.New("e:"u8 + sΔ1))]);
    });
    var (s, n, err) = split("go");
    fmt.Println("3 three mixed:", s, n, err);

    ref var warm = ref heap<Func<celsius, (celsius, pair, ж<pair>)>>(out var Ꮡwarm);
    mk(Ꮡwarm, [GoFunc("main.func4")] (slice<reflect.Value> a) => {
        var cΔ1 = (celsius)(a[0].Float() + 1.5D);
        ref var pΔ1 = ref heap<pair>(new pair(7, "seven"), out var ᏑpΔ1);
        return slice<reflect.Value>([reflect.ValueOf(cΔ1), reflect.ValueOf(pΔ1), reflect.ValueOf(ᏑpΔ1)]);
    });
    var (c, p, pp) = warm(20D);
    fmt.Println("4 named and struct:", c, p, pp.B);

    ref var nine = ref heap<Func<nint, (nint, nint, nint, nint, nint, nint, nint, @string, bool)>>(out var Ꮡnine);
    mk(Ꮡnine, [GoFunc("main.func5")] (slice<reflect.Value> a) => {
        nint b = (nint)a[0].Int();
        var outΔ1 = new slice<reflect.Value>(0, () => new(nil), 9);
        for (nint i = 0; i < 7; i++) {
            outΔ1 = append(outΔ1, reflect.ValueOf(b + i));
        }
        return append(outΔ1, reflect.ValueOf("eight"), reflect.ValueOf(true));
    });
    var (r1, r2, r3, r4, r5, r6, r7, r8, r9) = nine(10);
    fmt.Println("5 nine results:", r1, r2, r3, r4, r5, r6, r7, r8, r9);

    var @out = reflect.ValueOf((intSwap).OrTypedNilFunc()).Call(slice<reflect.Value>([reflect.ValueOf((nint)3), reflect.ValueOf((nint)4)]));
    fmt.Println("6 Call on a made func:", @out[0].Int(), @out[1].Int());

    ref var both = ref heap<Func<@string, pair>>(out var Ꮡboth);
    mk(Ꮡboth, [GoFunc("main.func6")] (slice<reflect.Value> a) => {
        @string sΔ2 = a[0].String();
        return slice<reflect.Value>([reflect.ValueOf(new pair(len(sΔ2), sΔ2))]);
    });
    fmt.Println("7 one struct result:", both("seven"));
}

} // end main_package

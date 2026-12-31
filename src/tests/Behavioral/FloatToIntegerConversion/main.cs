namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using reflect = reflect_package;
using time = time_package;
using ꓸꓸꓸreflectꓸType = variadic<reflect_package.Type>;

partial class main_package {

partial struct celsius /*num:float64*/;
partial struct ratio /*num:float32*/;
partial struct level /*num:int32*/;
partial struct mask /*num:uint8*/;
partial struct span /*num:int64*/;

internal static (nint, level, mask, time.Duration, span, uint32) defined(celsius c, ratio r) {
    return (trunc<nint>(c), (level)trunc<int32>(c), (mask)trunc<uint8>(r), (time.Duration)trunc<int64>(c + 1D), (span)trunc<int64>(r), trunc<uint32>(r));
}

internal static partial (nint, uint8) ownTrunc(float64 f) {
    var trunc = Δmath.Trunc;
    return (builtin.trunc<nint>(trunc(f)), builtin.trunc<uint8>(f));
}

internal static @string reflected(float64 f, params ꓸꓸꓸreflectꓸType typesʗp) {
    var types = typesʗp.sslice();

    @string @out = "";
    foreach (var (_, t) in range(types)) {
        @out += fmt.Sprint(reflect.ValueOf(f).Convert(t).Interface(), " ");
    }
    return @out;
}

internal static void main() {
    var values = slice<float64>([0.5D, 3.99D, -3.99D, -1D, 300D, -129.5D, 5e9D, -5e9D, 9.3e18D, 1.9e19D, 1e300D, Δmath.Inf(1), Δmath.Inf(-1), Δmath.NaN()]);

    foreach (var (_, f) in range(values)) {
        fmt.Println(f, "signed", trunc<nint>(f), trunc<int8>(f), trunc<int16>(f), trunc<int32>(f), trunc<int64>(f), trunc<rune>(f));
        fmt.Println(f, "unsigned", trunc<nuint>(f), trunc<uint8>(f), trunc<uint16>(f), trunc<uint32>(f), trunc<uint64>(f), trunc<uintptr>(f), trunc<byte>(f));
        fmt.Println(f, "float32", trunc<int64>((float32)f), trunc<uint32>((float32)f), trunc<int8>((float32)f));
        fmt.Print(f, " defined ");
        var (ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6) = defined((celsius)f, (ratio)(float32)f);
        fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6);
        fmt.Print(f, " own trunc ");
        var (ᴛ7, ᴛ8) = ownTrunc(f);
        fmt.Println(ᴛ7, ᴛ8);
        fmt.Println(f, "in expressions", trunc<int64>(f * 2D + 1D), (uint8)(trunc<uint8>(f) + 1), trunc<uint32>(-f), values[(trunc<nint>(f) & 1)], ((nint)1).Lsh((nuint)((int8)(trunc<int8>(f) & 7))));
        fmt.Println(f, "reflect", reflected(f, reflect.TypeFor<int64>(), reflect.TypeFor<int16>(), reflect.TypeFor<uint8>(),
            reflect.TypeFor<uint32>(), reflect.TypeFor<uint64>(), reflect.TypeFor<level>()));
    }
}

} // end main_package

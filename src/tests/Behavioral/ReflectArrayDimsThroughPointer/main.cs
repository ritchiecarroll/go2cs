namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using Δio = io_package;

partial class main_package {

internal static @string chain(reflect.Type t) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    for (nint depth = 0; depth < 8; depth++) {
        switch (t.Kind()) {
        case var ᴛ when ᴛ == reflect.Array: {
            fmt.Fprintf(new strings_BuilderжWriter(Ꮡb), "[%d]"u8, t.Len());
            break;
        }
        case var ᴛ when ᴛ == reflect.Pointer: {
            Ꮡb.WriteString("*");
            break;
        }
        case var ᴛ when ᴛ == reflect.Slice: {
            Ꮡb.WriteString("[]");
            break;
        }
        case var ᴛ when ᴛ == reflect.Chan: {
            Ꮡb.WriteString("chan ");
            break;
        }
        default: {
            Ꮡb.WriteString(t.Kind().String());
            return b.String();
        }}

        t = t.Elem();
    }
    return b.String();
}

internal static reflect.Type rebuild(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array: {
        return reflect.ArrayOf(t.Len(), rebuild(t.Elem()));
    }
    case var ᴛ when ᴛ == reflect.Pointer: {
        return reflect.PointerTo(rebuild(t.Elem()));
    }}

    return t;
}

internal static void report(@string label, reflect.Type t) {
    fmt.Printf("%-22s %-22v chain=%-28s rebuilt=%v\n"u8, label, t, chain(t), AreEqual(rebuild(t), t));
}

partial struct holder {
    public /*[4][4]*/ array<ж<array<int16>>> A = new(4);
    public /*[4][4]*/ ж<array<ж<array<int16>>>> P;
    public /*[4][4]*/ slice<ж<array<ж<array<int16>>>>> S;
    public /*[2][3]*/ channel<array<ж<array<int16>>>> C = channel<array<ж<array<int16>>>>.Nil(ChanCargo.Of(null, new nint[] { 2, 3 }));
}

internal static void take(/*[4][4]*/ ж<array<ж<array<uint32>>>> p, /*[2][3]*/ array<ж<array<byte>>> q) { q = q.Clone(); }

internal static reflect.Type typeOfValue<T, Tᴀ>(T x)
    where Tᴀ : IGoArrayDims
{
    x = x.ΔCopy();

    return reflect.TypeOf((x).OrTypedNilOf<T, Tᴀ>());
}

private sealed class ᴀ4_4 : IGoArrayDims { public static nint[] Dims { get; } = [4, 4]; }

internal static void main() {
    fmt.Println("(a) nil pointer conversions -- json-iterator's seven:");
    var oracle = slice<any>([
        ж<array<ж<array<bool>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<byte>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<float64>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<int32>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<ж<@string>>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<@string>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<uint8>>>>.NilBoxOfDims(4L, 4L)
    ]);
    foreach (var (i, x) in range(oracle)) {
        report(fmt.Sprintf("oracle[%d]"u8, i), reflect.TypeOf(x));
    }
    report("deeper", reflect.TypeOf(ж<array<ж<array<ж<array<int8>>>>>>.NilBoxOfDims(2L, 3L, 5L)));
    fmt.Println("byte==uint8:", AreEqual(reflect.TypeOf(oracle[1]), reflect.TypeOf(oracle[6])));

    fmt.Println("(b) a live value:");
    ref var v = ref heap<array<ж<array<nint>>>>(array<ж<array<nint>>>([Ꮡ(array<nint>([1, 2, 3, 4])), Ꮡ(new nint[]{}.array(4)), default, default]), out var Ꮡv);
    report("value", reflect.TypeOf(v.Clone()));
    report("&value", reflect.TypeOf(Ꮡv));
    fmt.Println("value==nil-conversion.Elem:", AreEqual(reflect.TypeOf(v.Clone()), reflect.TypeOf(ж<array<ж<array<nint>>>>.NilBoxOfDims(4L, 4L)).Elem()));

    fmt.Println("(c) struct fields:");
    var ht = reflect.TypeOf(new holder());
    for (nint i = 0; i < ht.NumField(); i++) {
        report("field "u8 + ht.Field(i).Name, ht.Field(i).Type);
    }
    fmt.Println("field A==S.Elem.Elem:", AreEqual(ht.Field(0).Type, ht.Field(2).Type.Elem().Elem()));

    fmt.Println("(d) func parameters:");
    var ft = reflect.TypeOf(take);
    report("In(0)", ft.In(0));
    report("In(1)", ft.In(1));
    fmt.Println("In(0).Elem.Len==field A.Len:", ft.In(0).Elem().Len() == ht.Field(0).Type.Len());

    fmt.Println("(e) slice and channel elements:");
    var s = GoReflect.WithElemDims(new slice<array<ж<array<int64>>>>(0, () => new(2)), 2, 3);
    report("slice.Elem", reflect.TypeOf(s.OrTypedNil(2L, 3L)).Elem());
    var arr = new array<ж<array<int64>>>[]{}.array(3, () => new(2));
    report("arr[:].Elem", reflect.TypeOf(GoReflect.WithElemDims(arr[..], 2, 3)).Elem());
    var ch = new channel<array<ж<array<int64>>>>(0, ChanCargo.Of(null, new nint[] { 2, 3 }));
    report("chan.Elem", reflect.TypeOf(ch.WithCargo(ChanCargo.Of(null, new nint[] { 2, 3 }))).Elem());
    fmt.Println("slice.Elem==chan.Elem:", AreEqual(reflect.TypeOf(s.OrTypedNil(2L, 3L)).Elem(), reflect.TypeOf(ch.WithCargo(ChanCargo.Of(null, new nint[] { 2, 3 }))).Elem()));

    fmt.Println("(f) a generic receiving the value:");
    report("typeOfValue(v)", typeOfValue<array<ж<array<nint>>>, ᴀ4_4>(v));
    fmt.Println("generic==value:", AreEqual(typeOfValue<array<ж<array<nint>>>, ᴀ4_4>(v), reflect.TypeOf(v.Clone())));
}

} // end main_package

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct rec {
    internal int32 a, b;
}

internal static /*[4]*/ ж<array<byte>> fromParameter(@unsafe.Pointer p) {
    return @unsafe.Pointer.ToArray<byte>(p, 4);
}

internal static void show(@string name, any p, bool isNil) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "refused:", r);
        }
    }, ref ᒐ);
    var t = reflect.TypeOf(p);
    var evalᴛ1 = t.Elem();
    var evalᴛ2 = evalᴛ1.Len();
    fmt.Printf("%s: nil=%v len=%d type=%s\n"u8, name, isNil, evalᴛ2, t);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pinned(@unsafe.Pointer np) {
    var pointers = @unsafe.Pointer.To<array<ж<nint>>>(np);
    var strs = @unsafe.Pointer.To<array<@string>>(np);
    var nested = @unsafe.Pointer.To<array<array<int32>>>(np);
    fmt.Println("pinned: nil", pointers == nil, strs == nil, nested == nil);
}

internal static void main() {
    @unsafe.Pointer np = default;
    uintptr zero = default;

    var literal = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)default, 4);
    var variable = @unsafe.Pointer.ToArray<byte>(np, 4);
    var number = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)zero, 4);
    var parameter = fromParameter(nil);
    var records = @unsafe.Pointer.ToArray<rec>(np, 3);
    var words = @unsafe.Pointer.ToArray<uintptr>(np, 4);
    var language = ж<array<byte>>.NilBoxOfDims(4L);

    show("unsafe.Pointer(nil)", literal.OrTypedNil(4L), literal == nil);
    show("nil variable", variable.OrTypedNil(4L), variable == nil);
    show("zero uintptr", number.OrTypedNil(4L), number == nil);
    show("through a parameter", parameter.OrTypedNil(4L), parameter == nil);
    show("[3]rec", records.OrTypedNil(3L), records == nil);
    show("[4]uintptr", words.OrTypedNil(4L), words == nil);
    show("language nil", language.OrTypedNil(4L), language == nil);

    fmt.Println("equal to the language's nil:", literal == language, variable == language, number == language);
    fmt.Println("len:", /* len(literal) */ (nint)4, /* len(records) */ (nint)3, /* len(words) */ (nint)4);

    pinned(np);
}

} // end main_package

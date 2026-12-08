namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;

partial class main_package {

partial struct quad /*[4]int32*/;

partial struct rec {
    public array<byte> A = new(3);
}

internal static reflect.Type i32 = reflect.TypeOf((int32)0);

internal static @string chain(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array: {
        return fmt.Sprintf("[%d]%s"u8, t.Len(), chain(t.Elem()));
    }
    case var ᴛ when ᴛ == reflect.Pointer: {
        return "*"u8 + chain(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        return "[]"u8 + chain(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Chan: {
        return "chan "u8 + chain(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return "map["u8 + chain(t.Key()) + "]"u8 + chain(t.Elem());
    }}

    return t.Kind().String();
}

internal static void check(@string name, Func<reflect.Type> f, reflect.Type want) { GoFrame ᒐ = default; try {
    defer([GoFunc("check.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%-24s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var t = f();
    var evalᴛ1 = t.String();
    var evalᴛ2 = chain(t);
    var evalᴛ3 = t.Size();
    fmt.Printf("%-24s %-22s %-22s size=%-3d same=%v\n"u8, name, evalᴛ1, evalᴛ2, evalᴛ3, AreEqual(t, want));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void line(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("line.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%-24s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%-24s %v\n"u8, name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void answersOrRefuses(@string name, Func<reflect.Type> f, reflect.Type want, @string wantChain) { GoFrame ᒐ = default; try {
    defer([GoFunc("answersOrRefuses.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r); if (strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known")) {
                fmt.Printf("%-24s ok\n"u8, name);
                return;
            }
            fmt.Printf("%-24s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var t = f();
    @string c = chain(t); if (c != wantChain || !AreEqual(t, want)) {
        fmt.Printf("%-24s WRONG: %v %s\n"u8, name, t, c);
        return;
    }
    fmt.Printf("%-24s ok\n"u8, name);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var a4 = reflect.ArrayOf(4, i32);
    var b3 = reflect.ArrayOf(3, reflect.TypeOf((byte)0));

    fmt.Println("unnamed arrays:");
    check("[4]int32", [GoFunc("main.func1")] () => reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem(), a4);
    check("[2][3]byte", [GoFunc("main.func2")] () => reflect.TypeOf(ж<array<array<byte>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.ArrayOf(2, b3));
    check("[0]int", [GoFunc("main.func3")] () => reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(0L)).Elem(), reflect.ArrayOf(0, reflect.TypeOf((nint)0)));
    check("*[4]int32", [GoFunc("main.func4")] () => reflect.TypeOf(ж<ж<array<int32>>>.NilBoxOfDims(4L)).Elem(), reflect.PointerTo(a4));
    check("[][4]int32", [GoFunc("main.func5")] () => reflect.TypeOf(ж<slice<array<int32>>>.NilBoxOfDims(4L)).Elem(), reflect.SliceOf(a4));
    check("map[string][4]int32", [GoFunc("main.func6")] () => reflect.TypeOf(ж<map<@string, array<int32>>>.NilBoxOfDims(4L)).Elem(), reflect.MapOf(reflect.TypeOf(""), a4));
    check("chan [3]byte", [GoFunc("main.func7")] () => reflect.TypeOf(ж<channel<array<byte>>>.NilBoxOfDims(3L)).Elem(), reflect.ChanOf(reflect.BothDir, b3));
    check("[2]*[3]byte", [GoFunc("main.func8")] () => reflect.TypeOf(ж<array<ж<array<byte>>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.ArrayOf(2, reflect.PointerTo(b3)));

    fmt.Println("built from TypeFor:");
    check("New([4]int32).Elem()", [GoFunc("main.func9")] () => reflect.New(reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()).Elem().Type(), a4);
    check("Zero([2][3]byte)", [GoFunc("main.func10")] () => reflect.Zero(reflect.TypeOf(ж<array<array<byte>>>.NilBoxOfDims(2L, 3L)).Elem()).Type(), reflect.ArrayOf(2, b3));
    line("New([4]int32).Elem().Len()", [GoFunc("main.func11")] () => reflect.New(reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()).Elem().Len());
    line("TypeFor == TypeOf(value)", [GoFunc("main.func12")] () => AreEqual(reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem(), reflect.TypeOf(new int32[]{}.array(4))));

    fmt.Println("controls:");
    check("quad", [GoFunc("main.func13")] () => reflect.TypeFor<quad>(), reflect.TypeOf(new quad(new int32[4].array())));
    check("rec", [GoFunc("main.func14")] () => reflect.TypeFor<rec>(), reflect.TypeOf(new rec()));
    check("int32", [GoFunc("main.func15")] () => reflect.TypeFor<int32>(), i32);

    fmt.Println("kept TypeFor (answers or refuses by name):");
    answersOrRefuses("map[[2]int32]bool", [GoFunc("main.func16")] () => reflect.TypeOf(ж<map<array<int32>, bool>>.NilBoxOfKeyDims([2L])).Elem(),
        reflect.MapOf(reflect.ArrayOf(2, i32), reflect.TypeOf(true)), "map[[2]int32]bool");
    answersOrRefuses("[2]quad", [GoFunc("main.func17")] () => reflect.TypeFor<array<quad>>(),
        reflect.ArrayOf(2, reflect.TypeOf(new quad(new int32[4].array()))), "[2][4]int32");
}

} // end main_package

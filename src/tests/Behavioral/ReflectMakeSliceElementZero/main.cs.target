namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct S4 {
    public nint N;
    public array<bool> A = new(4);
}

partial struct Grid {
    public array<array<int8>> G = new(2, () => new(3));
}

partial struct B4 /*[4]bool*/;

internal static void describe(@string label, reflect.Value v) {
    fmt.Printf("%s: %v len=%d\n"u8, label, v.Type(), v.Len());
}

internal static void main() {
    section("a", [GoFunc("main.func1")] () => {
        var sa = reflect.MakeSlice(reflect.TypeOf(GoReflect.WithElemDims(new array<bool>[]{}.slice(), 4)), 2, 2);
        describe("a elem0", sa.Index(0));
        describe("a elem1", sa.Index(1));
        sa.Index(1).Index(3).SetBool(true);
        fmt.Println("a value:", sa.Interface());
        var pa = @unsafe.Pointer.ToArray<bool>(sa.Index(0).Addr().UnsafePointer(), 4);
        pa.ElementRef(2) = true;
        fmt.Println("a after write through elem0's address:", sa.Interface());
    });

    section("b", [GoFunc("main.func2")] () => {
        var sb = reflect.MakeSlice(reflect.TypeOf(slice<S4>([])), 2, 2);
        describe("b elem1.A", sb.Index(1).Field(1));
        var pb = @unsafe.Pointer.ToArray<bool>(sb.Index(1).Field(1).Addr().UnsafePointer(), 4);
        pb.ElementRef(0) = true;
        fmt.Printf("b after write through elem1.A's address: %+v\n"u8, sb.Interface());
    });

    section("c", [GoFunc("main.func3")] () => {
        var sc = reflect.MakeSlice(reflect.TypeOf(slice<Grid>([])), 1, 1);
        describe("c elem0.G", sc.Index(0).Field(0));
        describe("c elem0.G[1]", sc.Index(0).Field(0).Index(1));
        sc.Index(0).Field(0).Index(1).Index(2).SetInt(7);
        fmt.Printf("c value: %+v\n"u8, sc.Interface());
    });

    section("d", [GoFunc("main.func4")] () => {
        var sd = reflect.MakeSlice(reflect.TypeOf(GoReflect.WithElemDims(new array<int32>[]{}.slice(), 4)), 1, 3);
        var full = sd.Slice(0, 3);
        describe("d elem2 (beyond len)", full.Index(2));
        full.Index(2).Index(1).SetInt(5);
        fmt.Println("d value over cap:", full.Interface());
    });

    section("e", [GoFunc("main.func5")] () => {
        var se = reflect.MakeSlice(reflect.TypeOf(GoReflect.WithElemDims(new B4[]{}.slice(), 4)), 2, 2);
        describe("e elem1", se.Index(1));
        fmt.Println("e value:", se.Interface());
    });

    section("f", [GoFunc("main.func6")] () => {
        var pf = reflect.New(reflect.TypeOf(new S4[]{}.array(2, () => new())));
        describe("f elem1.A", pf.Elem().Index(1).Field(1));
        var ff = @unsafe.Pointer.ToArray<bool>(pf.Elem().Index(1).Field(1).Addr().UnsafePointer(), 4);
        ff.ElementRef(3) = true;
        fmt.Printf("f value: %+v\n"u8, pf.Elem().Interface());
    });

    section("g", [GoFunc("main.func7")] () => {
        var sg = reflect.MakeSlice(reflect.TypeOf(GoReflect.WithElemDims(new array<bool>[]{}.slice(), 4)), 3, 3);
        @unsafe.Pointer p0 = sg.Index(0).Addr().UnsafePointer();
        @unsafe.Pointer p1 = sg.Index(1).Addr().UnsafePointer();
        fmt.Println("g distinct element addresses:", p0 != p1);
        @unsafe.Pointer.ElementRef<bool>(p1, 0, 4) = true;
        fmt.Println("g value:", sg.Interface());
    });

    section("h", [GoFunc("main.func8")] () => {
        var m = new slice<S4>(2, () => new());
        m[1].A[2] = true;
        fmt.Printf("h make control: %+v %d\n"u8, m, len(GoReflect.WithElemDims(new slice<array<bool>>(2, () => new(4)), 4)[1]));
    });

    section("i", [GoFunc("main.func9")] () => {
        var pv = reflect.New(reflect.TypeOf(GoReflect.WithElemDims(new array<bool>[]{}.slice(), 4))).Elem();
        pv.Set(reflect.MakeSlice(pv.Type(), 1, 1));
        pv.Grow(3);
        pv.SetLen(4);
        describe("i elem3", pv.Index(3));
        var pi = @unsafe.Pointer.ToArray<bool>(pv.Index(3).Addr().UnsafePointer(), 4);
        pi.ElementRef(1) = true;
        fmt.Println("i value:", pv.Interface());
    });

    section("j", [GoFunc("main.func10")] () => {
        var sj = reflect.MakeSlice(reflect.TypeOf(slice<S4>([])), 1, 1);
        sj = reflect.Append(sj, reflect.Zero(reflect.TypeOf(new S4())));
        var last = sj.Index(1);
        describe("j elem1.A", last.Field(1));
        var pj = @unsafe.Pointer.ToArray<bool>(last.Field(1).Addr().UnsafePointer(), 4);
        pj.ElementRef(3) = true;
        fmt.Printf("j value: %+v\n"u8, sj.Interface());
    });

    section("k", [GoFunc("main.func11")] () => {
        var pk = reflect.New(reflect.TypeOf(slice<S4>([]))).Elem();
        pk.Grow(2);
        pk.SetLen(2);
        describe("k elem1.A", pk.Index(1).Field(1));
        pk.Index(1).Field(1).Index(2).SetBool(true);
        fmt.Printf("k value: %+v\n"u8, pk.Interface());
    });
}

internal static partial void section(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("section.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name + ": panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

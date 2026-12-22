namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct point {
    public @string Name;
    public array<nint> At = new(2);
}

/*[2][2]*/ partial struct grid /*[2]array<nint>*/;

/*[2]*/ partial struct rows /*[]array<nint>*/;

/*[3][2]*/ partial struct table /*[3]array<nint>*/;

public partial struct digest /*[4]byte*/;

partial struct signed {
    public digest Sum;
}

partial struct empty {
}

internal static nint copyOf(any dst, any src) {
    return reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(src));
}

internal static void slices() {
    var src = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    var dst = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    var kept = dst[0][..];
    nint n = copyOf(dst.OrTypedNil(2L), src.OrTypedNil(2L));
    src[0][0] = 9;
    fmt.Println("copy", n, dst.OrTypedNil(2L), src.OrTypedNil(2L), kept);
    kept[1] = 7;
    fmt.Println("a slice of the element", dst.OrTypedNil(2L), src.OrTypedNil(2L));
}

internal static void elements() {
    var points = slice<point>([new("a", array<nint>([1, 2]))]);
    var pointsTo = new slice<point>(1, () => new());
    copyOf(pointsTo, points);
    (points[0].At[0], points[0].Name) = (9, "b");
    fmt.Println("struct", pointsTo, points);

    var grids = GoReflect.WithElemDims(new grid[]{new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array()}.slice(), 2, 2);
    var gridsTo = GoReflect.WithElemDims(new slice<grid>(1), 2, 2);
    copyOf(gridsTo.OrTypedNil(2L, 2L), grids.OrTypedNil(2L, 2L));
    grids[0][1][0] = 9;
    fmt.Println("nested", gridsTo.OrTypedNil(2L, 2L), grids.OrTypedNil(2L, 2L));

    var named = new rows(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2));
    var namedTo = new rows(GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2)), 2));
    copyOf(namedTo, named);
    named[0][1] = 9;
    fmt.Println("defined slice", namedTo, named);

    var pointers = GoReflect.WithElemDims(new array<ж<nint>>[]{array<ж<nint>>([@new<nint>()])}.slice(), 1);
    var pointersTo = GoReflect.WithElemDims(new slice<array<ж<nint>>>(1, () => new(1)), 1);
    copyOf(pointersTo.OrTypedNil(1L), pointers.OrTypedNil(1L));
    pointers[0][0].Value = 5;
    pointers[0][0] = default;
    fmt.Println("pointers", pointersTo[0][0].Value, pointers[0][0] == nil);

    var anys = slice<any>([array<nint>([1, 2]), (@string)"s", default]);
    var anysTo = new slice<any>(3);
    copyOf(anysTo, anys);
    fmt.Println("interface", anysTo);
    fmt.Println("empty struct", copyOf(new slice<empty>(3), new slice<empty>(2)));
}

internal static void arrays() {
    ref var src = ref heap<table>(new table(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.array()), out var Ꮡsrc);
    ref var dst = ref heap(new table(), out var Ꮡdst);
    nint fromSlice = reflect.Copy(reflect.ValueOf(Ꮡdst).Elem(), reflect.ValueOf(GoReflect.WithElemDims(src[1..], 2)));
    src[1][0] = 9;
    fmt.Println("to an array", fromSlice, dst, src);

    var to = GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2)), 2);
    reflect.Copy(reflect.ValueOf(to.OrTypedNil(2L)), reflect.ValueOf(Ꮡsrc).Elem());
    src[2][0] = 8;
    fmt.Println("from an array", to.OrTypedNil(2L), src);

    ref var sum = ref heap(new digest(), out var Ꮡsum);
    fmt.Println("defined array", reflect.Copy(reflect.ValueOf(Ꮡsum).Elem(), reflect.ValueOf(slice<byte>("abcde"u8))), sum.Clone());
    ref var s = ref heap(new signed(), out var Ꮡs);
    reflect.Copy(reflect.ValueOf(Ꮡs).Elem().Field(0), reflect.ValueOf("wxyz"));
    var sums = GoReflect.WithElemDims(new slice<digest>(2), 4);
    reflect.Copy(reflect.ValueOf(sums).Index(1), reflect.ValueOf(Ꮡs.ᏑSum).Elem());
    s.Sum[0] = 0;
    fmt.Println("a field and an element", s, sums);
}

internal static void overlap() {
    var up = slice<nint>([1, 2, 3, 4]);
    copyOf(up[1..], up);
    var down = slice<nint>([1, 2, 3, 4]);
    copyOf(down, down[1..]);
    fmt.Println("overlap", up, down);

    var upArrays = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([2, 2]), array<nint>([3, 3])}.slice(), 2);
    copyOf((GoReflect.WithElemDims(upArrays[1..], 2)).OrTypedNil(2L), upArrays.OrTypedNil(2L));
    upArrays[0][0] = 9;
    var downArrays = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([2, 2]), array<nint>([3, 3])}.slice(), 2);
    copyOf(downArrays.OrTypedNil(2L), (GoReflect.WithElemDims(downArrays[1..], 2)).OrTypedNil(2L));
    downArrays[2][0] = 9;
    fmt.Println("overlapping arrays", upArrays.OrTypedNil(2L), downArrays.OrTypedNil(2L));

    copyOf(upArrays.OrTypedNil(2L), upArrays.OrTypedNil(2L));
    fmt.Println("onto itself", upArrays.OrTypedNil(2L));
}

internal static void appendSlice() {
    var src = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var grown = reflect.AppendSlice(reflect.ValueOf(GoReflect.WithElemDims(new array<nint>[]{array<nint>([0, 0])}.slice(), 2)), reflect.ValueOf(src.OrTypedNil(2L))).Interface()._<slice<array<nint>>>(2);
    src[0][0] = 9;
    fmt.Println("append", grown.OrTypedNil(2L), src.OrTypedNil(2L));

    var room = GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2), 4), 2);
    var within = reflect.AppendSlice(reflect.ValueOf(room.OrTypedNil(2L)), reflect.ValueOf(src.OrTypedNil(2L))).Interface()._<slice<array<nint>>>(2);
    src[1][1] = 8;
    fmt.Println("append in place", within.OrTypedNil(2L), (GoReflect.WithElemDims(room[..3], 2)).OrTypedNil(2L), src.OrTypedNil(2L));

    within = reflect.AppendSlice(reflect.ValueOf(within.OrTypedNil(2L)), reflect.ValueOf((GoReflect.WithElemDims(within[..1], 2)).OrTypedNil(2L))).Interface()._<slice<array<nint>>>(2);
    within[0][0] = 5;
    fmt.Println("append itself", within.OrTypedNil(2L));
}

internal static void main() {
    slices();
    elements();
    arrays();
    overlap();
    appendSlice();

    var text = new slice<byte>(3);
    fmt.Println("string", reflect.Copy(reflect.ValueOf(text), reflect.ValueOf("héllo")), text);

    mismatch(slice<nint>([1]), slice<@string>(["a"]));
    mismatch(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2), GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2, 3])}.slice(), 3));
    mismatch(GoReflect.WithElemDims(new digest[]{new byte[]{}.array(4)}.slice(), 4), GoReflect.WithElemDims(new array<byte>[]{new byte[]{}.array(4)}.slice(), 4));
}

internal static void mismatch(any dst, any src) { GoFrame ᒐ = default; try {
    defer([GoFunc("mismatch.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    copyOf(dst, src);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

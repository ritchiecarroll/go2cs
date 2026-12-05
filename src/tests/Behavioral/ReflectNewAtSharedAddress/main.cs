namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct S {
    public int8 A;
    public int16 B;
    public @string C;
}

partial struct W {
    public int32 X;
    public int32 Y;
    public array<int32> Z = new(2);
}

internal static void arrayElements() {
    var typ = reflect.TypeOf(new bool[]{}.array(4));
    var p = reflect.New(typ);
    @unsafe.Pointer tok = p.UnsafePointer();

    for (nint i = 0; i < 4; i++) {
        @unsafe.Pointer ep = reflect.NewAt(typ, tok).Elem().Index(i).Addr().UnsafePointer();
        (@unsafe.Pointer.To<bool>(ep)).Value = i != 2;
    }

    fmt.Println("array:", p.Elem().Interface());
}

internal static void structFields() {
    var typ = reflect.TypeOf(new S());
    var p = reflect.New(typ);
    p.Elem().Set(reflect.ValueOf(new S(A: 1, B: 2, C: "c")));
    @unsafe.Pointer tok = p.UnsafePointer();

    var typʗ1 = typ;
    [GoFunc("structFields.func1")] @unsafe.Pointer field(nint i) => reflect.NewAt(typʗ1, tok).Elem().Field(i).Addr().UnsafePointer();

    var a = ~@unsafe.Pointer.To<int8>(field(0));
    var b = ~@unsafe.Pointer.To<int16>(field(1));
    @string c = ~@unsafe.Pointer.To<@string>(field(2));
    fmt.Println("read:", a, b, c);

    (@unsafe.Pointer.To<int16>(field(1))).Value = 20;
    (@unsafe.Pointer.To<@string>(field(2))).Value = "cc";
    fmt.Println("written:", p.Elem().Interface());
}

internal static void fieldAtOffset() {
    var typ = reflect.TypeOf(new S());
    var p = reflect.New(typ);
    p.Elem().Set(reflect.ValueOf(new S(A: 3, B: 4, C: "d")));
    @unsafe.Pointer tok = p.UnsafePointer();

    _ = p.Elem().Field(0).Addr().UnsafePointer();

    var off = /* unsafe.Offsetof(S{}.B) */ (uintptr)2;
    var bv = reflect.NewAt(reflect.TypeOf((int16)0), @unsafe.Add(tok, off)).Elem();
    fmt.Println("offset read:", bv.Int());

    bv.SetInt(40);
    fmt.Println("offset written:", p.Elem().Interface());
}

internal static void offsetIntoArrayField() {
    var typ = reflect.TypeOf(new W());
    var p = reflect.New(typ);
    p.Elem().Set(reflect.ValueOf(new W(X: 5, Y: 6, Z: array<int32>([7, 8]))));
    @unsafe.Pointer tok = p.UnsafePointer();

    _ = p.Elem().Field(0).Addr().UnsafePointer();

    var yv = reflect.NewAt(reflect.TypeOf((int32)0), @unsafe.Add(tok, /* unsafe.Offsetof(W{}.Y) */ (uintptr)4)).Elem();
    fmt.Println("array field offset read:", yv.Int());
    yv.SetInt(60);

    var zv = reflect.NewAt(reflect.TypeOf((int32)0), @unsafe.Add(tok, /* unsafe.Offsetof(W{}.Z) */ (uintptr)8 + 4)).Elem();
    zv.SetInt(80);
    fmt.Println("array field offset written:", p.Elem().Interface());
}

internal static void main() {
    arrayElements();
    structFields();
    fieldAtOffset();
    offsetIntoArrayField();
}

} // end main_package

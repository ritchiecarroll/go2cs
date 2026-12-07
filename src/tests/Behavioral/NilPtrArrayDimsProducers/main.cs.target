namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct holder {
    internal /*[2]*/ ж<array<int8>> p;
}

/*[3][2]*/ partial struct grid /*[3]array<uint8>*/;

internal static readonly ж<ж<array<uint16>>> ᏑpkgZero = new StaticBox<ж<array<uint16>>>(default(ж<array<uint16>>));
internal static ref ж<array<uint16>> pkgZero => ref ((StaticBox<ж<array<uint16>>>)ᏑpkgZero).ValueSlot;
internal static ж<array<nint>> pkgNil = default;
internal static ж<grid> pkgNamed;

internal static void show(@string label, reflect.Type t) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        if (recover() != nil) {
            fmt.Println(label, t, "refused");
        }
    }, ref ᒐ);

    var evalᴛ1 = t.Len();
    fmt.Println(label, t, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ж<array<int32>> local = ж<array<int32>>.NilBoxOfDims(4L);
    show("local zero:", reflect.TypeOf(local.OrTypedNil()).Elem());
    ж<array<nint>> assigned = ж<array<nint>>.NilBoxOfDims(3L);
    assigned = ж<array<nint>>.NilBoxOfDims(3L);
    show("assigned nil:", reflect.TypeOf(assigned.OrTypedNil()).Elem());
    show("conversion:", reflect.TypeOf(ж<array<byte>>.NilBoxOfDims(8L)).Elem());

    ref var localNil = ref heap<ж<array<nint>>>(out var ᏑlocalNil);

    localNil = default;
    show("local = nil:", reflect.TypeOf(localNil.OrTypedNil()).Elem());
    show("package zero:", reflect.TypeOf(pkgZero.OrTypedNil()).Elem());
    show("package = nil:", reflect.TypeOf(pkgNil.OrTypedNil()).Elem());
    show("package named:", reflect.TypeOf(pkgNamed.OrTypedNil()).Elem());

    show("&local = nil:", reflect.TypeOf(ᏑlocalNil).Elem().Elem());
    show("&package zero:", reflect.TypeOf(ᏑpkgZero).Elem().Elem());

    holder h = default;
    show("struct field:", reflect.TypeOf(h.p.OrTypedNil()).Elem());
    var elems = slice<ж<array<nint>>>([default]);
    show("slice element:", reflect.TypeOf(elems[0].OrTypedNil()).Elem());
    array<ж<array<nint>>> arr = new(2);
    show("array element:", reflect.TypeOf(arr[1].OrTypedNil()).Elem());
    var byName = new map<@string, ж<array<nint>>>{};
    show("map miss:", reflect.TypeOf(byName["x"].OrTypedNil()).Elem());
    var ch = new channel<ж<array<nint>>>(1);
    ch.ᐸꟷ(default);
    show("receive:", reflect.TypeOf(ᐸꟷ(ch).OrTypedNil()).Elem());
    any boxed = h.p.OrTypedNil();
    fmt.Printf("%T %v\n"u8, boxed, boxed == nil);

    var values = new map<@string, array<nint>>{};
    show("map literal value:", reflect.TypeOf(values).Elem());
    var made = new map<@string, array<nint>>();
    show("make value:", reflect.TypeOf(made).Elem());
    var keys = new map<array<byte>, bool>();
    show("make key:", reflect.TypeOf(keys).Key());
    var nested = new map<@string, map<nint, array<float64>>>{};
    show("nested value:", reflect.TypeOf(nested).Elem().Elem());
    fmt.Printf("%T %T\n"u8, values, keys);
    values["a"] = array<nint>([1, 2, 3, 4]);
    delete(values, "a"u8);
    show("emptied again:", reflect.TypeOf(values).Elem());
    var full = new map<@string, array<rune>>{["x"] = array<rune>(['a', 'b'])};
    show("map literal entries:", reflect.TypeOf(full).Elem());
}

} // end main_package

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct holder {
    internal /*[2]*/ ж<array<int8>> p;
}

/*[3][2]*/ partial struct grid /*[3]array<uint8>*/;

internal static readonly ж<ж<array<uint16>>> ᏑpkgZero = new StaticBox<ж<array<uint16>>>(ж<array<uint16>>.NilBoxOfDims(5L));
internal static ref ж<array<uint16>> pkgZero => ref ((StaticBox<ж<array<uint16>>>)ᏑpkgZero).ValueSlot;
internal static ж<array<nint>> pkgNil = ж<array<nint>>.NilBoxOfDims(6L);
internal static ж<grid> pkgNamed = ж<grid>.NilBoxOfDims(3L, 2L);

internal static void show(@string label, reflect.Type t) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        if (recover() != nil) {
            fmt.Println(label, t, "refused");
        }
    }, ref ᒐ);

    fmt.Println(label, t, t.Len());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ж<array<int32>> local = ж<array<int32>>.NilBoxOfDims(4L);
    show("local zero:", reflect.TypeOf(local.OrTypedNil(4L)).Elem());
    ж<array<nint>> assigned = ж<array<nint>>.NilBoxOfDims(3L);
    assigned = ж<array<nint>>.NilBoxOfDims(3L);
    show("assigned nil:", reflect.TypeOf(assigned.OrTypedNil(3L)).Elem());
    show("conversion:", reflect.TypeOf(ж<array<byte>>.NilBoxOfDims(8L)).Elem());

    ref var localNil = ref heap(ж<array<nint>>.NilBoxOfDims(3L), out var ᏑlocalNil);
    show("local = nil:", reflect.TypeOf(localNil.OrTypedNil(3L)).Elem());
    show("package zero:", reflect.TypeOf(pkgZero.OrTypedNil(5L)).Elem());
    show("package = nil:", reflect.TypeOf(pkgNil.OrTypedNil(6L)).Elem());
    show("package named:", reflect.TypeOf(pkgNamed.OrTypedNil(3L, 2L)).Elem());

    show("&local = nil:", reflect.TypeOf(ᏑlocalNil).Elem().Elem());
    show("&package zero:", reflect.TypeOf(ᏑpkgZero).Elem().Elem());

    holder h = default;
    show("struct field:", reflect.TypeOf(h.p.OrTypedNil(2L)).Elem());
    var elems = GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4);
    show("slice element:", reflect.TypeOf(elems[0].OrTypedNil(4L)).Elem());
    array<ж<array<nint>>> arr = new(2);
    show("array element:", reflect.TypeOf(arr[1].OrTypedNil(4L)).Elem());
    var byName = GoReflect.WithMapElemDims(new map<@string, ж<array<nint>>>{}, 4);
    show("map miss:", reflect.TypeOf(byName["x"].OrTypedNil(4L)).Elem());
    var ch = new channel<ж<array<nint>>>(1, ChanCargo.Of(null, new nint[] { 7 }));
    ch.ᐸꟷ(default);
    show("receive:", reflect.TypeOf(ᐸꟷ(ch).OrTypedNil(7L)).Elem());
    any boxed = h.p.OrTypedNil(2L);
    fmt.Printf("%T %v\n"u8, boxed, boxed == nil);

    var values = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 4);
    show("map literal value:", reflect.TypeOf(values.OrTypedNil(4L)).Elem());
    var made = GoReflect.WithMapElemDims(new map<@string, array<nint>>(), 4);
    show("make value:", reflect.TypeOf(made.OrTypedNil(4L)).Elem());
    var keys = GoReflect.WithMapKeyDims(new map<array<byte>, bool>(), 8);
    show("make key:", reflect.TypeOf(keys.OrTypedNilKeyDims([8L])).Key());
    var nested = GoReflect.WithMapElemDims(new map<@string, map<nint, array<float64>>>{}, 2);
    show("nested value:", reflect.TypeOf(nested.OrTypedNil(2L)).Elem().Elem());
    fmt.Printf("%T %T\n"u8, values.OrTypedNil(4L), keys.OrTypedNilKeyDims([8L]));
    values["a"] = array<nint>([1, 2, 3, 4]);
    delete(values, "a"u8);
    show("emptied again:", reflect.TypeOf(values.OrTypedNil(4L)).Elem());
    var full = GoReflect.WithMapElemDims(new map<@string, array<rune>>{["x"] = array<rune>(['a', 'b'])}, 2);
    show("map literal entries:", reflect.TypeOf(full.OrTypedNil(2L)).Elem());
}

} // end main_package

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Sigset /*[2]uint32*/;

partial struct holder {
    internal /*[3]*/ ж<array<uint16>> versym;
}

internal static partial nint takeArg(ж<Sigset> p) { return reflect.ValueOf(p.OrTypedNil(2L)).Type().Elem().Len(); }

internal static /*[5]*/ ж<array<byte>> ret() { return ж<array<byte>>.NilBoxOfDims(5L); }

internal static partial void main() {
    var a = Ꮡ(array<nint>([1, 2, 3]));
    a = ж<array<nint>>.NilBoxOfDims(3L);
    fmt.Println("assign local  Len:", reflect.ValueOf(a.OrTypedNil(3L)).Len(), "Cap:", reflect.ValueOf(a.OrTypedNil(3L)).Cap());

    holder h = default;
    h.versym = ж<array<uint16>>.NilBoxOfDims(3L);
    fmt.Println("assign field  elem len:", reflect.ValueOf(h.versym.OrTypedNil(3L)).Type().Elem().Len());

    fmt.Println("argument      elem len:", takeArg(ж<Sigset>.NilBoxOfDims(2L)));

    fmt.Println("result        elem len:", reflect.ValueOf(ret().OrTypedNil(5L)).Type().Elem().Len());

    fmt.Println("conversion    Len:", reflect.ValueOf(ж<array<nint>>.NilBoxOfDims(7L)).Len());
}

} // end main_package

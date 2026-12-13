namespace go;

using fmt = fmt_package;
using fieldlib = EmbeddedStructNamedField.fieldlib_package;
using EmbeddedStructNamedField;

partial class main_package {

partial struct field {
    internal @string name;
    internal slice<nint> idx;
}

partial struct decodingField {
    /*embed*/ internal field field;
    internal ж<nint> typInfo;
}

partial struct pointerField {
    /*embed*/ internal ж<field> field;
    internal @string tag;
}

internal static void main() {
    var d = new decodingField(field: new field(name: "a", idx: [2, 3]));
    d.name += "b"u8;
    d.idx[0] = 7;
    fmt.Println(d.name, d.idx, d.typInfo == nil);

    var p = new pointerField(field: Ꮡ(new field(name: "p")), tag: "t");
    p.name += "q"u8;
    p.idx = append(p.idx, (nint)9);
    fmt.Println(p.name, p.idx, p.tag, p.field.name);

    fmt.Println(fieldlib.NewEncoding("x").Describe());
    fmt.Println(fieldlib.NewDecoding("y").Name());
}

} // end main_package

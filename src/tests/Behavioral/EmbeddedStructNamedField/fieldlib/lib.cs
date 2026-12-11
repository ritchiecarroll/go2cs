namespace go.EmbeddedStructNamedField;

using fmt = fmt_package;

partial class fieldlib_package {

partial struct field {
    internal @string name;
    internal int64 nameAsInt;
    internal slice<nint> idx;
}

partial struct EncodingField {
    /*embed*/ internal field field;
    internal slice<byte> cborName;
}

partial struct DecodingField {
    /*embed*/ internal field field;
    internal ж<nint> typInfo;
}

public static ж<EncodingField> NewEncoding(@string n) {
    return Ꮡ(new EncodingField(field: new field(name: n, nameAsInt: 7, idx: [1]), cborName: slice<byte>("!"u8)));
}

internal static @string Describe⁔(/*this*/ ref EncodingField e) {
    e.idx = append(e.idx, (nint)2);
    return fmt.Sprint(e.name, (@string)e.cborName, e.nameAsInt, e.idx);
}

public static DecodingField NewDecoding(@string n) { return new DecodingField(field: new field(name: n)); }

internal static @string Name⁔(/*this*/ DecodingField d) { return d.name; }

} // end fieldlib_package

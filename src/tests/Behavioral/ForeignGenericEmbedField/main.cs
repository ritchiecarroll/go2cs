namespace go;

using fmt = fmt_package;
using boxlib = ForeignGenericEmbedField.boxlib_package;
using ForeignGenericEmbedField;

partial class main_package {

partial struct deep {
    public nint N;
}

partial struct mid {
    /*embed*/ internal deep deep;
}

partial struct outer {
    /*embed*/ public ForeignGenericEmbedField.boxlib_package.Box<nint> Box;
    /*embed*/ internal mid mid;
}

partial struct outerP {
    /*embed*/ public ж<ForeignGenericEmbedField.boxlib_package.Box<@string>> Box;
    /*embed*/ internal mid mid;
}

partial struct alone {
    /*embed*/ public ForeignGenericEmbedField.boxlib_package.Box<float64> Box;
}

internal static void main() {
    var o = new outer(Box: new boxlib.Box<nint>(V: 7, N: 1));
    o.N = 5;
    o.V += 2;
    fmt.Println("value:", o.N, o.Box.N, o.mid.deep.N, o.V);

    var p = new outerP(Box: Ꮡ(new boxlib.Box<@string>(V: "go", N: 2)));
    p.N++;
    p.V += "2cs"u8;
    fmt.Println("pointer:", p.N, p.Box.N, p.mid.deep.N, p.V);

    var a = new alone();
    a.N = 9;
    a.V = 1.5D;
    fmt.Println("alone:", a.N, a.Box.N, a.V);
}

} // end main_package

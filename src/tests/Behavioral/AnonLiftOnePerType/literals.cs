namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct cat {
}

internal static @string Name(this cat _) { return "cat"; }

internal partial struct inLiterals_a /*dyn*/ {
    public nint X;
}

internal partial interface inLiterals_n /*dyn*/ {
    @string Name();
}

internal partial struct inLiterals_type /*dyn*/ {
    public inLiterals_a A;
}

internal static partial void inLiterals() {
    fmt.Printf("%T\n"u8, new inLiterals_a(10));

    inLiterals_n n = new cat();
    fmt.Println(n.Name());

    foreach (var (_, e) in range(entries)) {
        fmt.Printf("%s %T %v\n"u8, e.name, e.val, e.val);
    }

    var v = entries[0].val._<inLiterals_type>();
    v.A = new inLiterals_a(4);
    fmt.Println(v, v.A == new inLiterals_a(4));
}

} // end main_package

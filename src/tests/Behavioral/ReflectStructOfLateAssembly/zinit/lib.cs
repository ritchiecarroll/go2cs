namespace go.go;

using fmt = fmt_package;

partial class zinit_package {

internal static void init() {
    fmt.Println("zinit init");
}

public partial struct Make_R0 /*dyn*/ {
    public nint ZField;
}

public static Make_R0 Make() { return new Make_R0(9); }

} // end zinit_package

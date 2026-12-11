namespace go.go;

partial class lateshapes_package {

public partial struct Make_R0 /*dyn*/ {
    public nint LateField7;
}

public static Make_R0 Make() { return new Make_R0(7); }

public partial struct Pair_R0 /*dyn*/ {
    public @string A; /*`json:"a"`*/
    internal nint b;
}

public static Pair_R0 Pair() {
    return new Pair_R0("x", 2);
}

} // end lateshapes_package

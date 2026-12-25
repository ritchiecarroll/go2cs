namespace go.NamedInterfaceField;

partial class lib_package {

partial struct Pos /*num:nint*/;

internal static nint Position⁔(/*this*/ Pos p) { return (nint)p; }

partial interface Node {
    nint Position();
}

partial struct Chain {
    /*embed*/ public Pos Pos;
    public Node Node;
}

} // end lib_package

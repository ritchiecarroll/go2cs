namespace go.NamedInterfaceField;

using @base = go.NamedInterfaceField.base_package;
using go.NamedInterfaceField;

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

partial struct Over {
    /*embed*/ public go.NamedInterfaceField.base_package.Pos Pos;
    public Node Node;
}

partial struct OverPointer {
    /*embed*/ public ж<go.NamedInterfaceField.base_package.Place> Place;
    public Node Node;
}

partial struct Leaf {
    /*embed*/ public Pos Pos;
}

partial struct Box<T> {
    public T At;
}

internal static nint Position⁔<T>(/*this*/ Box<T> b) { return 22; }

} // end lib_package

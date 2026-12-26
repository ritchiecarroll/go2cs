namespace go.go;

using errors = errors_package;

partial class xpkgvar_package {

partial struct Node {
    public nint N;
}

internal static @string Name⁔(/*this*/ Node n) { return "node"; }

partial interface Namer {
    @string Name();
}

public static error Err = errors.New("first");
public static error NoErr;
public static any Any = (nint)1;
public static Namer Iface = new Node(1);
public static ж<Node> Ptr = Ꮡ(new Node(1));
public static ж<Node> NoPtr;
public static ж<Node> Lazy = build();
public static readonly ж<ж<Node>> ᏑOwn = new StaticBox<ж<Node>>(Ꮡ(new Node(2)));
public static ref ж<Node> Own => ref ((StaticBox<ж<Node>>)ᏑOwn).ValueSlot;
internal static ж<ж<Node>> ownAddr = ᏑOwn;

internal static ж<Node> build() { return Ꮡ(new Node(40)); }

public static bool SameOwn(ж<ж<Node>> p) { return p == ownAddr; }

public static partial (@string, nint) State() { return (Err.Error(), Ptr.N); }

} // end xpkgvar_package

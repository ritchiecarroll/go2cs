namespace go.WitnessDeclIntrinsic;

partial class api_package {

partial interface Object {
    ж<@string> GetName();
}

partial struct Pod {
    public @string Name;
}

internal static ж<@string> GetName⁔(/*this*/ ж<Pod> Ꮡp) { return Ꮡp.ᏑName; }

partial struct Node {
    public @string ID;
}

internal static ж<@string> GetName⁔(/*this*/ ж<Node> Ꮡn) { return Ꮡn.ᏑID; }

} // end api_package

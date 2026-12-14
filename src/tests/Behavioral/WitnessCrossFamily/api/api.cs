namespace go.WitnessCrossFamily;

partial class api_package {

partial interface Object {
    @string GetName();
}

partial struct Node {
    public @string Name;
}

internal static @string GetName⁔(/*this*/ ref Node n) { return n.Name; }

partial struct Item {
    public @string ID;
}

internal static @string GetName⁔(/*this*/ Item i) { return i.ID; }

} // end api_package

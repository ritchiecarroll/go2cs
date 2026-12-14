namespace go.WitnessKeptBody;

partial class api_package {

partial interface Object {
    @string GetName();
}

partial struct Pod {
    public @string Name;
}

internal static @string GetName⁔(/*this*/ ref Pod p) { return "pod/"u8 + p.Name; }

partial struct PodList {
    public slice<Pod> Items;
}

internal static @string GetName⁔(/*this*/ ref PodList l) { return "podlist"; }

} // end api_package

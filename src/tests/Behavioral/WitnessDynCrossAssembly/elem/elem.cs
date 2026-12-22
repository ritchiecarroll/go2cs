namespace go.WitnessDynCrossAssembly;

partial class elem_package {

partial struct Cfg {
    public ж<@string> Name;
}

internal static ж<@string> GetName⁔(/*this*/ ref Cfg c) { return c.Name; }

partial struct Val {
    public @string N;
}

internal static @string Label⁔(/*this*/ Val v) { return "v:"u8 + v.N; }

} // end elem_package

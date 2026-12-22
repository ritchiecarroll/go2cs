namespace go.WitnessForeignConstraintAppend;

partial class keys_package {

partial struct Key {
    public @string Name;
}

internal static Key Of⁔(/*this*/ Key k) { return k; }

partial interface Keyed {
    Key Of();
}

partial struct Link {
    public @string Target;
}

internal static Key Of⁔(/*this*/ ref Link l) { return new Key(Name: l.Target); }

} // end keys_package

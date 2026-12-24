namespace go.WitnessTypeOwnConstraint;

partial class models_package {

partial struct Branch {
    public @string Name;
}

internal static @string ID⁔(/*this*/ ref Branch b) { return "branch "u8 + b.Name; }

partial struct Tag {
    public @string Name;
}

internal static @string ID⁔(/*this*/ Tag t) { return "tag "u8 + t.Name; }

} // end models_package

namespace go.ShapeWitnessForeignElement;

using shape = go.ShapeWitnessForeignElement.shape_package;
using go.ShapeWitnessForeignElement;

partial class elem_package {

partial struct Item {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Item i) { return "item:"u8 + i.N; }

internal static shape.Named Rename⁔(/*this*/ ж<Item> Ꮡi, @string s) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.N += s;
    return new ItemжNamed(Ꮡi);
}

partial struct Tag /*@string*/;

internal static @string Name⁔(/*this*/ Tag t) { return "tag:"u8 + ((@string)t); }

internal static shape.Named Rename⁔(/*this*/ Tag t, @string s) { return t + ((Tag)s); }

} // end elem_package

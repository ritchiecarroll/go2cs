namespace go.WitnessRetainedSlice;

using core = go.WitnessRetainedSlice.core_package;
using go.WitnessRetainedSlice;

partial class lib_package {

partial struct Field {
    public @string Key;
    public Renderer Value;
}

partial interface Renderer {
    @string Render();
}

public static Field Marks<T, TΔMarker>(@string key, slice<T> values)
    where TΔMarker : struct, coreꓸMarkerΔshape<T>
{
    return new Field(key, (marks<T>)values);
}

partial struct marks<T> /*[]T*/;

internal static @string Render⁔<T>(/*this*/ marks<T> ms) {
    @string s = "";

    foreach (var (_, vᴛ1) in range<T>(ms)) {
        var m = vᴛ1.ΔCopy();

        s += show(((any)(m).OrTypedNilOf())?._<core.Marker>());
    }

    return s;
}

internal static partial @string show(core.Marker m) {
    return m.Mark();
}

} // end lib_package

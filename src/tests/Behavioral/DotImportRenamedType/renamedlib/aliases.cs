global using Speaker = go.fmt_package.Stringer;
global using Names = go.slice<go.@string>;
global using Transform = System.Func<nint, nint>;
global using PlainRef = go.ж<go.DotImportRenamedType.renamedlib_package.Plain>;
global using PlainAlias = go.DotImportRenamedType.renamedlib_package.Plain;
global using MarkerAlias = go.DotImportRenamedType.renamedlib_package.Marker;

namespace go.DotImportRenamedType;

using fmt = fmt_package;

partial class renamedlib_package {

partial struct voice {
    internal @string word;
}

internal static @string String⁔(/*this*/ voice v) {
    return v.word;
}

public static any Voice(@string word) {
    return new voice(word);
}

} // end renamedlib_package

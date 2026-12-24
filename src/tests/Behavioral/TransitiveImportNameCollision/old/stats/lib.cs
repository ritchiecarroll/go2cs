namespace go.TransitiveImportNameCollision.old;

partial class stats_package {

partial interface Handler {
    @string Tag();
}

partial struct Tagged /*@string*/;

internal static @string Tag⁔(/*this*/ Tagged t) { return "old "u8 + ((@string)t); }

} // end stats_package
